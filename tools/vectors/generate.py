#!/usr/bin/env python3
"""Run only pinned, verbatim pure functions; never import a flocks runtime."""
import ast
import base64
import datetime
import hashlib
import hmac
import json
import os
from pathlib import Path
from types import SimpleNamespace
import urllib.parse

ROOT = Path(__file__).resolve().parents[2]
SOURCES = json.loads((Path(__file__).with_name("sources.json")).read_text())
NOW = 1700000000
NONCE = "00000000-0000-4000-8000-000000000001"


class FixedDateTime(datetime.datetime):
    @classmethod
    def utcnow(cls):
        return datetime.datetime.fromtimestamp(NOW, datetime.timezone.utc).replace(tzinfo=None)


def extract(record):
    """Verify complete source and exact line slices before compiling those slices."""
    root = os.environ.get("SF_FLOCKS_REFERENCE")
    if not root:
        raise ValueError("SF_FLOCKS_REFERENCE must point to an archive of the pinned reference commit")
    base = Path(root).resolve()
    source = (base / record["file"]).resolve()
    if not source.is_relative_to(base):
        raise ValueError("reference path escapes the configured archive")
    data = source.read_bytes()
    if hashlib.sha256(data).hexdigest() != record["fileSHA256"]:
        raise ValueError("source hash mismatch: " + record["file"])
    nodes = {n.name: n for n in ast.walk(ast.parse(data)) if isinstance(n, ast.FunctionDef)}
    lines = data.splitlines(keepends=True)
    env = {"base64": base64, "hashlib": hashlib, "hmac": hmac,
           "time": SimpleNamespace(time=lambda: NOW), "uuid": SimpleNamespace(uuid4=lambda: NONCE),
           "datetime": SimpleNamespace(datetime=FixedDateTime), "up": urllib.parse,
           "WAF_SERVICE_NAME": "waf"}
    for function in record["functions"]:
        node = nodes[function["name"]]
        start = min([node.lineno] + [d.lineno for d in node.decorator_list])
        if (start, node.end_lineno) != (function["startLine"], function["endLine"]):
            raise ValueError("source line mismatch: " + function["name"])
        source = b"".join(lines[start - 1:node.end_lineno])
        if hashlib.sha256(source).hexdigest() != function["sha256"]:
            raise ValueError("function hash mismatch: " + function["name"])
        # A class wrapper preserves all original indentation of the static method.
        wrapper = "class Extracted:\n" if node.col_offset else ""
        exec(compile("from __future__ import annotations\n" + wrapper + source.decode(),
                     record["file"], "exec"), env)
        if wrapper:
            env[function["name"]] = getattr(env["Extracted"], function["name"])
    return env


def generate():
    upstream = {record["id"]: extract(record) for record in SOURCES}
    vectors = {"version": 1, "sources": SOURCES, "huorong": [], "huawei": [], "atrust": []}
    for index, body in enumerate(['', '{"name":"测试 x"}', '{"n":1}', '{"n":2}', '{"n":3}']):
        entry = dict(name="body-" + str(index), unixSeconds=NOW, secretId="fake-secret-id",
                     secretKey="fake-secret-key", method="POST", path="/api/client/list", bodyText=body)
        entry["authorization"] = upstream["huorong"]["_build_auth_header"](
            entry["secretId"], entry["secretKey"], entry["method"], entry["path"], body)
        vectors["huorong"].append(entry)
    # The signer takes exact wire bytes. Lists/null are already normalized by SFP;
    # no second implementation of Huawei canonicalization produces expected values.
    for name, path, query, query_input, body in [
        ("empty-body", "/v1/fake-project/waf/instance", "", {}, ""),
        ("unicode-list-null", "/v1/fake-project/waf/instance", "enabled=true&q=%E8%93%9D+%E5%9B%A2&tag=a%2Fb&tag=x+y",
         {"q": "蓝 团", "tag": ["a/b", None, "x y"], "enabled": True, "ignored": None}, '{"name":"测试 x"}'),
        ("trailing-slash", "/v1/fake-project/waf/instance/", "z=2", {"z": 2}, '[null,"测试"]'),
        ("root", "/", "", {}, "{}"),
    ]:
        entry = dict(name=name, unixSeconds=NOW, ak="fake-huawei-ak", sk="fake-huawei-sk", method="POST",
                     host="waf.fixture.invalid:8443", path=path, query=query, queryInput=query_input, bodyText=body)
        entry["headers"] = upstream["huawei"]["_build_aksk_headers"](
            entry["ak"], entry["sk"], entry["method"], entry["host"], path, query, body.encode())
        vectors["huawei"].append(entry)
    for name, query, body in [
        ("fixed-create", {}, '{"name":"alice"}'),
        ("unicode-list-boolean-null", {"q": "蓝 团", "tag": ["a/b", None, "x y"], "enabled": True, "ignored": None}, '{"name":"测试 x"}'),
    ]:
        entry = dict(name=name, unixSeconds=NOW, nonce=NONCE, appId="ak_test", appSecret="sk_test",
                     path="/api/v3/user/create", query=query, bodyText=body)
        entry["queryText"] = upstream["atrust"]["_query_string"](query)
        entry["headers"] = upstream["atrust"]["_signature_headers"](
            SimpleNamespace(app_id=entry["appId"], app_secret=entry["appSecret"]), entry["path"], entry["queryText"], body)
        vectors["atrust"].append(entry)
    vectors["waf360Encoding"] = [{"input": value, "base64": upstream["waf360"]["_b64"](value)}
                                 for value in ["fake-user", "fake-password", "假口令 +/="]]
    vectors["waf360Cookies"] = []
    for name, root, role, vsys, platform in [
        ("numeric", 1, 2, 3, "fake-platform"),
        ("boolean-platform", True, False, 7, True),
        ("empty-platform", False, 0, 0, ""),
        ("false-platform", 1, 2, 3, False),
    ]:
        session = dict(token="fake-session-token", fromrootvsys=root, role=role, vsysId=vsys, platform=platform)
        fixture = SimpleNamespace(username="fake-user", _session=session)
        vectors["waf360Cookies"].append(dict(name=name, username=fixture.username, session=session,
                                            cookie=upstream["waf360"]["_cookie_header"](fixture)))
    parameters = rsa_inputs(upstream["onesig"]["_rsa_oaep_encrypt"])
    if parameters != rsa_inputs(upstream["onesigLegacy"]["_rsa_oaep_encrypt"]):
        raise ValueError("OneSIG versions disagree on RSA reference parameters")
    vectors["rsa"] = dict(parameters=parameters, sourceIds=["onesig", "onesigLegacy"])
    return vectors


def rsa_inputs(encrypt):
    from cryptography.hazmat.primitives import hashes, serialization
    from cryptography.hazmat.primitives.asymmetric import padding, rsa
    private = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    public_pem = private.public_key().public_bytes(
        serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo).decode()
    plaintext = "fake-password-测试-only"
    parameters = []
    for name, algorithm in [("sha1", hashes.SHA1()), ("sha256", hashes.SHA256())]:
        ciphertext = base64.b64decode(encrypt(public_pem, plaintext, name))
        restored = private.decrypt(ciphertext, padding.OAEP(mgf=padding.MGF1(algorithm), algorithm=algorithm, label=None))
        if restored.decode() != plaintext:
            raise ValueError("upstream RSA round trip failed")
        parameters.append(dict(hash=algorithm.name, mgf1Hash=algorithm.name, label=None))
    # Keys and randomized ciphertext never leave this invocation. Record only
    # the upstream OAEP parameters verified by successful decryption.
    return parameters


if __name__ == "__main__":
    output = ROOT / "testdata/flocks-auth-vectors.json"
    output.parent.mkdir(exist_ok=True)
    output.write_text(json.dumps(generate(), ensure_ascii=False, indent=2) + "\n")
    print(output.relative_to(ROOT))
