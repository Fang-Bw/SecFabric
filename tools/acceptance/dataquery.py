#!/usr/bin/env python3
"""Exercise every R9 data API using curl against an owned demo on a random port."""
import argparse
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[2]

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, default=ROOT / '.cache/r9/secfabric')
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix='secfabric-r9-curl-', dir='/tmp') as temporary:
        work = Path(temporary)
        with socket.socket() as listener:
            listener.bind(('127.0.0.1', 0))
            port = listener.getsockname()[1]
        assert port != 8080
        config = work / 'config.yaml'
        config.write_text(f'Name: r9-curl\nHost: 127.0.0.1\nPort: {port}\nDataDir: {work}/data\nSecurity:\n  CookieSecure: false\nLog:\n  Level: error\n')
        env = dict(os.environ, SF_META_DSN='', SF_BOOTSTRAP_ADMIN_PASSWORD='fake-r9-bootstrap-key')
        origin = f'http://127.0.0.1:{port}'
        cookie = work / 'cookies.txt'
        log = (work / 'server.log').open('w')
        proc = subprocess.Popen([args.binary.resolve(), 'demo', '--config', config], env=env, stdout=log, stderr=subprocess.STDOUT)
        try:
            for _ in range(300):
                assert proc.poll() is None, 'demo exited before readiness'
                result = subprocess.run(['curl', '--silent', '--max-time', '1', origin + '/readyz'], capture_output=True)
                if result.returncode == 0 and json.loads(result.stdout).get('status') in ('ok', 'ready'):
                    break
                if result.returncode == 0:
                    # Readiness uses a stable HTTP status regardless of body shape.
                    status = subprocess.check_output(['curl', '--silent', '-o', str(work / 'ready-response'), '-w', '%{http_code}', origin + '/readyz'])
                    if status == b'200':
                        break
                time.sleep(.05)
            else:
                raise AssertionError('demo readiness timeout')
            count = 0
            def request(method, path, body=None, token=None, binary=False):
                nonlocal count
                output = work / 'response'
                command = ['curl', '--silent', '--show-error', '--max-time', '60', '-X', method, '-b', str(cookie), '-c', str(cookie), '-o', str(output), '-w', '%{http_code}', '-H', 'Content-Type: application/json']
                if token:
                    command += ['-H', 'Authorization: Bearer ' + token]
                if body is not None:
                    command += ['--data-binary', '@-']
                command += [origin + path]
                result = subprocess.run(command, input=None if body is None else json.dumps(body).encode(), capture_output=True, check=True)
                assert result.stdout == b'200', (method, path, result.stdout, output.read_text())
                count += 1
                print(f'PASS curl {method} {path.split("?")[0]}', flush=True)
                return output.read_bytes() if binary else json.loads(output.read_bytes())
            request('POST','/api/v1/auth/login',{'username':'admin','password':'fake-r9-bootstrap-key'})
            request('POST','/api/v1/auth/change-password',{'currentPassword':'fake-r9-bootstrap-key','newPassword':'fake-r9-updated-key'})
            kinds=request('GET','/api/v1/data/kinds');assert len(kinds['items'])==11
            spec={'kind':'event','dataTypes':['process_start'],'q':'host_ip=10.20.0.10 pname=curl','time':{'earliest':'-7d','latest':'now'},'limit':1000}
            result=request('POST','/api/v1/data/searches',spec);assert result['basis']['matched']>0
            prefix='/api/v1/data/searches/'+result['id']
            for path in ['/events?page=1&pageSize=10','/timeline?span=auto','/fields/pname/top?limit=10','/groups?by=host_ip,pname&limit=50']:
                assert 'basis' in request('GET',prefix+path)
            assert request('GET',prefix+'/export?format=csv&columns=event_time,host_ip,pname',binary=True).startswith(b'event_time,host_ip,pname')
            assert 'basis' in request('GET',prefix+'/export?format=json')
            parsed=request('POST','/api/v1/data/parse',{'kind':'event','q':'pname=curl'});assert parsed['representable']
            request('POST','/api/v1/data/parse',{'kind':'event','filter':parsed['filter']})
            saved=request('POST','/api/v1/data/queries',{'name':'R9 curl','shared':True,'spec':spec})
            request('GET','/api/v1/data/queries')
            request('PATCH','/api/v1/data/queries/'+str(saved['id']),{'name':'R9 updated','shared':False,'spec':spec})
            request('DELETE','/api/v1/data/queries/'+str(saved['id']))
            request('GET','/api/v1/data/history')
            token=request('POST','/api/v1/auth/tokens',{'name':'R9 curl OAPI','scopes':['data:search']})['secret']
            request('GET','/oapi/v1/data/kinds',token=token)
            assert request('POST','/oapi/v1/data/search',spec,token=token)['basis']['matched']>0
            partial=request('POST','/api/v1/data/searches',{'kind':'alert','dataTypes':['c2']});assert partial['partial']
            print(f'PASS {count} curl requests, all data API routes, OAPI, CSV/JSON and fault-source partial results', flush=True)
        finally:
            proc.terminate()
            try:
                proc.wait(timeout=15)
            except subprocess.TimeoutExpired:
                proc.kill();proc.wait(timeout=5)
            log.close()
        with socket.socket() as check:
            assert check.connect_ex(('127.0.0.1',port)) != 0, 'owned backend still listening'
    print('PASS owned demo stopped and temporary directory removed', flush=True)

if __name__ == '__main__':
    main()
