#!/usr/bin/env python3
"""Generate authored, offline-only SFP demo packages (no external inputs)."""
import json
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
def write(path,obj):
 path.parent.mkdir(parents=True,exist_ok=True);path.write_text(json.dumps(obj,ensure_ascii=False,indent=2)+'\n')
sets={'hids':{'asset':['host','process','port','account','software'],'event':['process_start','login','file'],'alert':[''],'baseline':[''],'risk':['weak_password']},'edr':{'event':['process_start','network_connection'],'alert':['']},'scanner':{'vulnerability':[''],'risk':['exposure','misconfiguration']},'ndr':{'event':['network_connection','dns'],'alert':['']},'intel':{'intel':['ip','domain','hash','url']}}
alerts=['malware','brute_force','webshell','c2','exploit','lateral_movement','privilege_escalation','suspicious_process','recon','data_exfiltration','other']
for name,kinds in sets.items():
 p=ROOT/'packages/demo'/('demo-'+name)
 write(p/'package.yaml',dict(apiVersion='secfabric.io/v1',kind='Package',metadata=dict(name='demo-'+name,version='1.0.1',displayName=dict(en='Demo '+name.upper(),zh=name.upper()+' 演示数据源'),description=dict(en='Deterministic local demonstration data',zh='确定性本地演示数据'),vendor='demo',product=name,deviceTypes=['other'],license='Apache-2.0',redistributable=True,source=dict(kind='native',**{'from':'manual'})),spec=dict(engine='>=0.1.0'),catalog=dict(category='demo',vendor=dict(id='secfabric',title=dict(en='SecFabric',zh='SecFabric')),product=dict(id=name,title=dict(en='Demo '+name.upper(),zh=name.upper()+' 演示数据源')),tier='builtin',sources=['manual'],verification='none',tags=['demo'],mock='demo/demo-'+name)))
 auth={'hids':dict(type='apikey',apikey={'in':'header','name':'X-API-Key','value':'${secret.credential}'}),'edr':dict(type='session',session=dict(login=dict(method='POST',path='/login',body=dict(username='${config.username}',password='${secret.credential}'),success='resp.status == 200',extract=dict(token='resp.body.token')),apply=dict(headers={'Authorization':'Bearer ${auth.token}'}),ttl='20m',reloginWhen='resp.status == 401')),'scanner':dict(type='basic',basic=dict(username='${config.username}',password='${secret.credential}')),'ndr':dict(type='sign',sign=dict(headers={'X-Signature':"${hmacSHA256Hex(secret.credential, request.path + '?' + request.query)}"})),'intel':dict(type='apikey',apikey={'in':'query','name':'api_key','value':'${secret.credential}'})}[name]
 connector=dict(transport='http',http=dict(baseURL='${config.base_url}',tlsVerify=True,timeout='10s',rateLimit=dict(rps=10000,burst=10000),maxConcurrency=8,maxResponseBytes='20MiB'),credentials=dict(type='object',required=['base_url','credential','username'],properties=dict(base_url=dict(type='string',format='uri',title='Base URL'),username=dict(type='string',default='demo',title='Username'),credential={'type':'string','title':'Credential','x-sf-secret':True})),auth=auth)
 write(p/'connector.yaml',connector)
 operations=[dict(id='system.info',title=dict(zh='系统信息',en='System information'),kind='readonly',risk='L0',idempotent=True,input=dict(type='object'),request=dict(method='GET',path='/health'))]
 write(p/'tests/probe.yaml',dict(probe=dict(operation='system.info',input={},versionExpr='result.data.version',**{'assert':'result.data.version == "1.0.0"'})))
 datasets=[];cases=[]
 for kind,subs in kinds.items():
  dictionary=json.loads((ROOT/'internal/datakind/dict'/(kind+'.yaml')).read_text());common=json.loads((ROOT/'internal/datakind/dict/common.yaml').read_text());fields=common+dictionary['fields']
  for sub in subs:
   did=kind+('-'+sub if sub else '');datatype=alerts if kind=='alert' else ([sub] if sub else [])
   mapping={}
   for f in fields:
    key=f['key']
    if key in ['kind','source_device_id','source_device','source_vendor','source_product','raw']:continue
    prop=('endpoint_' if name=='edr' else '')+key
    mapping[key]=f"has(r.{prop}) ? r.{prop} : null"
   mapping['data_type']=repr(sub)
   mapping['event_time']={'hids':"timestamp(int(r.ts) / 1000) + duration(string(int(r.ts) % 1000) + 'ms')",'ndr':"timestamp(r.observed.replace(' ', 'T') + '+08:00')"}.get(name,'timestamp(r.'+('endpoint_' if name=='edr' else '')+'event_time)')
   if kind=='alert':mapping['data_type']="enumMap('alert_type', r."+('endpoint_' if name=='edr' else '')+"data_type)"
   enums={'alert_type':{('EDR_'+s.upper() if name=='edr' else s):s for s in alerts}} if kind=='alert' else {}
   push={}
   if name in ['hids','scanner','ndr']:
    push['host_ip']=dict(ops=['eq','in'],input=dict(ip="${q.op == 'in' ? q.value.join(',') : q.value}"))
    push['severity']=dict(ops=['gte'],input=dict(min_level='${q.value}'))
   if name=='hids' and sub in ['process_start','process']:push['pname']=dict(ops=['eq'],input=dict(process_name='${q.value}'))
   if name=='intel':push['ioc_value']=dict(ops=['eq'],input=dict(ioc='${q.value}'))
   ds=dict(id=did,kind=kind,data_types=datatype,operation='data.'+did.replace('-','.'),time=dict(field='event_time',pushdown={'from':'${q.time.from}','to':'${q.time.to}'}),pushdown=push,limits=dict(maxRows=5000),map=mapping,enums=enums)
   datasets.append(ds)
   props={k:dict(type='string',default='') for k in ['from','to','ip','process_name','min_level','ioc']};props['min_level']=dict(type='number',default=-1)
   query={k:'${input.'+k+'}' for k in ['from','to','ip','process_name','ioc']};query['min_level']='${input.min_level}'
   if name=='hids':pagination=dict(type='page',pageParam='page',limitParam='size',pageSize=500,maxPages=100,startPage=1);response=dict(items='resp.body.data.items',total='resp.body.data.total')
   elif name=='scanner':pagination=dict(type='offset',offsetParam='offset',limitParam='limit',pageSize=500,maxPages=100);response=dict(items='resp.body.results',total='resp.body.total')
   else:
    cursor='search_after' if name=='ndr' else 'cursor';next_expr='resp.body.'+('search_after' if name=='ndr' else 'cursor' if name=='edr' else 'next');pagination=dict(type='cursor',cursorParam=cursor,limitParam='limit',pageSize=500,maxPages=100,nextCursor=next_expr);response=dict(items='resp.body.'+('hits' if name=='ndr' else 'records' if name=='edr' else 'items'),total='resp.body.'+('count' if name=='edr' else 'total'))
   operations.append(dict(id=ds['operation'],title=dict(zh=did+' 查询',en='Query '+did),kind='readonly',risk='L0',idempotent=True,input=dict(type='object',properties=props,required=['from','to']),request=dict(method='GET',path='/records/'+did,query=query),response=response,pagination=pagination))
   std={'event_time':'2026-10-06T09:00:00Z','data_type':'c2' if kind=='alert' else sub,'host_ip':'10.20.0.10','host_name':'demo-host','os_type':'linux','severity':3,'vendor_type':'demo'}
   raw={('endpoint_' if name=='edr' else '')+k:v for k,v in std.items()}
   if name=='hids':del raw['event_time'];raw['ts']=1791277200000
   if name=='ndr':del raw['event_time'];raw['observed']='2026-10-06 17:00:00'
   if name=='edr' and kind=='alert':raw['endpoint_data_type']='EDR_C2'
   expected={k:std.get(k) for k in mapping}
   payload={'hids':dict(data=dict(items=[raw],total=1)),'edr':dict(records=[raw],count=1,cursor=''),'scanner':dict(results=[raw],total=1),'ndr':dict(hits=[raw],total=1,search_after=''),'intel':dict(items=[raw],total=1,next='')}[name]
   mocks=[]
   if name=='edr':mocks.append(dict(match=dict(method='POST',path='/login',bodyJSON=dict(username='demo',password='fake-demo-offline-key')),respond=dict(status=200,body=dict(token='fake-demo-session-token'))))
   match=dict(method='GET',path='/records/'+did)
   if name=='hids':match['headers']={'X-API-Key':'fake-demo-offline-key'}
   if name=='edr':match['headers']={'Authorization':'Bearer fake-demo-session-token'}
   if name=='ndr':match['headers']={'X-Signature':'*'}
   # The executor mock treats '*' as literal; HMAC is verified against the live local mock instead.
   if name=='ndr':match.pop('headers')
   mocks.append(dict(match=match,respond=dict(status=200,body=payload)))
   translated={'from':'2026-10-06T09:00:00Z','to':'2026-10-06T10:00:00Z'}
   condition={}
   if 'host_ip' in push:condition=dict(field='host_ip',op='eq',value='10.20.0.10');translated['ip']='10.20.0.10'
   cases.append(dict(name=did+' normalization and translation',dataset=did,filter=condition,time=dict(earliest='2026-10-06T09:00:00Z',latest='2026-10-06T10:00:00Z'),config=dict(username='demo'),secret=dict(credential='fake-demo-offline-key'),mock=mocks,expect=dict(success=True,rows=[expected],input=translated)))
 write(p/'operations/data.yaml',dict(operations=operations));write(p/'datasets.yaml',dict(datasets=datasets));write(p/'tests/cases/datasets.yaml',dict(cases=cases))
 (p/'README.md').write_text(f'# demo-{name}\n\nApache-2.0 authored simulator package. Start with `secfabric mock {name} --listen 127.0.0.1:0 --seed 42`. Supply the generated credential and URL when adding a device.\n\nData is deterministic per seed and UTC hour; only reserved external addresses and `.example` domains are used. Authentication: {auth["type"]}. Pagination: {pagination["type"]}.\n\nRun `secfabric pkg test packages/demo/demo-{name}` for normalization and input translation fixtures. These fixtures use obvious fake credentials.\n')
