#!/usr/bin/env python3
"""Execute only hash-pinned pure Apache-2.0 functions, never plugin handlers."""
import datetime
import hashlib
import importlib.util
import json
from pathlib import Path
import urllib.parse

ROOT = Path(__file__).resolve().parents[2]
NOW = 1700000000


def generate():
    spec = importlib.util.spec_from_file_location('reference_extract', Path(__file__).with_name('generate.py'))
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    sources = json.loads(Path(__file__).with_name('builtin_sources.json').read_text())
    upstream = {r['id']: helper.extract(r) for r in sources}
    upstream['onesec']['sha1'] = hashlib.sha1
    result = {'sources': sources, 'unixSeconds': NOW, 'query': []}
    for plugin in ('tdp', 'onesec', 'onesig'):
        function = '_signed_query' if plugin == 'onesig' else '_build_auth_params'
        for key, secret in [('fake-key', 'fake-secret'), ('fake-密钥+/', 'fake-密码=')]:
            result['query'].append(dict(plugin=plugin, key=key, secret=secret,
                                        expected=upstream[plugin][function](key, secret)))
    result['sip'] = dict(username='fake-user', password='fake-password', desc='0', rand=NOW*1000 % 2147483647)
    result['sip']['auth'] = upstream['sip']['_auth3'](**result['sip'])
    result['qingteng'] = []
    for query, body in [({}, '{}'), ({'name': '蓝 团', 'page': '1'}, '{"name":"蓝 团"}')]:
        result['qingteng'].append(dict(query=query, body=body,
            get=upstream['qingteng']['_build_get_sign']('fake-com-id', query, NOW, 'fake-sign-key'),
            post=upstream['qingteng']['_build_body_sign']('fake-com-id', body, NOW, 'fake-sign-key')))
    env = upstream['xdr']
    class FixedTime(datetime.datetime):
        @classmethod
        def now(cls, tz=None):
            return datetime.datetime.fromtimestamp(NOW, tz)
    env.update(datetime=FixedTime, timezone=datetime.timezone, urlparse=urllib.parse.urlparse,
               urlencode=urllib.parse.urlencode, quote=urllib.parse.quote,
               SDK_HOST_KEY='sdk-host', CONTENT_TYPE_KEY='content-type', SDK_CONTENT_TYPE_KEY='sdk-content-type',
               DEFAULT_CONTENT_TYPE='application/json', SIGN_DATE_KEY='sign-date', AUTH_HEADER_KEY='Authorization',
               TOTAL_STR='HMAC-SHA256\n%s\n%s',
               EXTEND_HEADER='algorithm=HMAC-SHA256, Access=%s, SignedHeaders=%s, Signature=%s')
    result['xdr'] = []
    for body in ['', '{}', '{"name":"蓝 团","n":1}', '[null,"x/y"]']:
        query = {'q': '蓝 团', 'z': '1'}
        headers = env['_sign_request']('fake-key', 'fake-secret', 'POST', 'https://fixture.invalid:8443/api/xdr/v1/alerts/list', {'content-type':'application/json'}, query, body)
        result['xdr'].append(dict(body=body, query=urllib.parse.urlencode(sorted(query.items())), headers=headers))
    return result

if __name__ == '__main__':
    (ROOT / 'testdata/flocks-builtin-auth-vectors.json').write_text(json.dumps(generate(), ensure_ascii=False, indent=2)+'\n')
