import { test, expect, type Page } from '@playwright/test';
import { createServer, request, type Server } from 'node:http';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { startMock, stopMock, type MockProcess } from '../e2e-support/vendor-mock';
import { post, launchRow, preview, submit, approve, rollback } from '../e2e-support/response-flow';
import type { JsonSchema } from '../src/lib/resources';

type Entry = {id:string;name:string;path:string;version:string;mock:string;verification:string};
type Change = {id:number;status:string;drift:boolean;targets:{deviceName:string;status:string;verified:boolean}[]};
type Proxy = {server:Server;url:string;fault:boolean};
const directory=resolve('../.cache/r12c/screenshots');
async function faultProxy(mock:MockProcess):Promise<Proxy>{
  const proxy:Proxy={server:createServer(),url:'',fault:false};
  proxy.server.on('request',(incoming,outgoing)=>{
    if(proxy.fault){outgoing.writeHead(503,{'content-type':'application/json'});outgoing.end('{}');return;}
    const destination=new URL(incoming.url??'/',mock.url);
    const forward=request(destination,{method:incoming.method,headers:incoming.headers},response=>{
      outgoing.writeHead(response.statusCode??502,response.headers);response.pipe(outgoing);
    });
    forward.on('error',()=>{outgoing.writeHead(502);outgoing.end();});incoming.pipe(forward);
  });
  await new Promise<void>(done=>proxy.server.listen(0,'127.0.0.1',done));
  const address=proxy.server.address();if(!address || typeof address==='string')throw new Error('Missing local proxy address');
  expect([8080,8081]).not.toContain(address.port);proxy.url='http://127.0.0.1:'+address.port;return proxy;
}
async function provision(page:Page,entry:Entry,proxy:Proxy,mock:MockProcess,name:string){
  const installed=await post<{package:{id:number}}>(page.request,'/catalog/'+entry.id+'/install',{});
  const detail=await (await page.request.get('/api/v1/packages/'+installed.package.id)).json() as {credentials:JsonSchema};
  const all:Record<string,unknown>={base_url:proxy.url,username:'demo',password:mock.credential,tls_verify:true,api_token:mock.credential,api_id:'fake-mock-api-id',api_key:'fake-mock-api-key',api_secret:mock.credential,app_id:'fake-mock-api-id',app_secret:mock.credential,secret_id:'demo',secret_key:mock.credential,ak:'fake-mock-ak',sk:mock.credential,project_id:'fake-project',policy_id:'fake-policy',block_group_id:'17',block_group_uuid:'story-deny',interface_verified:true,policy_enforced:true,block_group_enforced:true,lang:'zh-CN'};
  const config:Record<string,unknown>={},secrets:Record<string,unknown>={};
  for(const [key,field] of Object.entries(detail.credentials.properties??{})){
    if(all[key]!==undefined)(field['x-sf-secret']?secrets:config)[key]=all[key];
  }
  return post<{id:number}>(page.request,'/devices',{name,packageName:entry.name,packageVersion:entry.version,config,secrets,labels:{round:'r12c'}});
}

test('R12c multi-vendor incident response, irreversible tasks, account and group lifecycle',async({page,browser})=>{
  const mocks:MockProcess[]=[],proxies:Proxy[]=[],shots:string[]=[],errors:string[]=[],evidence:unknown[]=[];
  await mkdir(directory,{recursive:true});
  const capture=async(name:string,p=page)=>{
    await expect(p.locator('.loading')).toHaveCount(0);
    expect(errors).toEqual([]);expect(await p.evaluate(()=>document.documentElement.scrollWidth>innerWidth)).toBe(false);
    await p.evaluate(()=>scrollTo({top:0,behavior:'instant'}));await p.screenshot({path:resolve(directory,name+'.png'),animations:'disabled',fullPage:['02-c2-five-vendor-plan','08-isolate-irreversible-plan','09-scan-submission-plan','10-account-kickout-plan'].includes(name)});shots.push(name+'.png');
  };
  page.on('pageerror',e=>errors.push(e.message));
  await page.addInitScript(()=>{if(!localStorage.getItem('secfabric-language'))localStorage.setItem('secfabric-language','en');if(!localStorage.getItem('secfabric-theme'))localStorage.setItem('secfabric-theme','light');});
  await post(page.request,'/auth/login',{username:'admin',password:'fake-e2e-bootstrap-password'});
  await post(page.request,'/auth/change-password',{currentPassword:'fake-e2e-bootstrap-password',newPassword:'fake-r12c-changed-password'});
  const reviewer=await post<{user:{id:number}}>(page.request,'/users',{username:'r12c.reviewer',displayName:'Independent reviewer',password:'fake-r12c-reviewer-password'});
  const roles=await (await page.request.get('/api/v1/roles')).json() as {items:{id:number;name:string}[]};
  await post(page.request,'/users/'+reviewer.user.id+'/bindings',{roleId:roles.items.find(r=>r.name==='admin')!.id});
  const reviewContext=await browser.newContext({baseURL:`http://127.0.0.1:${process.env.SF_E2E_PORT}`});
  const review=await reviewContext.newPage();review.on('pageerror',e=>errors.push(e.message));
  await review.addInitScript(()=>{if(!localStorage.getItem('secfabric-language'))localStorage.setItem('secfabric-language','en');if(!localStorage.getItem('secfabric-theme'))localStorage.setItem('secfabric-theme','light');});
  try{
    await post(review.request,'/auth/login',{username:'r12c.reviewer',password:'fake-r12c-reviewer-password'});
    await post(review.request,'/auth/change-password',{currentPassword:'fake-r12c-reviewer-password',newPassword:'fake-independent-approval-password'});
    const settings=await (await page.request.get('/api/v1/settings/guardrails')).json();
    expect((await page.request.put('/api/v1/settings/guardrails',{data:{...settings,batchThreshold:2}})).ok()).toBeTruthy();
    const catalog=await (await page.request.get('/api/v1/catalog?pageSize=200')).json() as {items:Entry[]};
    const products=['chaitin-safeline-v1-0-0','sangfor-af-v8-0-85','huaweicloud-waf','threatbook-onesig-v2-5-3-20260321','qianxin-secgate3600-v3-6-6-0','huorong-edr-v1-0','sangfor-atrust-v3'];
    const devices:{id:number;name:string}[]=[];
    for(const product of products){
      const entry=catalog.items.find(e=>e.path.endsWith("/"+product))!;
      const mock=await startMock(entry.mock,mocks),proxy=await faultProxy(mock);proxies.push(proxy);
      const name='r12c-'+['safeline','af','huawei','onesig','secgate','huorong','atrust'][devices.length];
      const device=await provision(page,entry,proxy,mock,name);devices.push({...device,name});
    }
    await page.goto('/devices/'+devices[5].id);
    await page.getByRole('tab',{name:'Capabilities and data support',exact:true}).click();
    await expect(page.getByText('Submission only',{exact:true})).toHaveCount(3);await capture('01-device-support-en');
    const targetNames=devices.slice(0,5).map(d=>d.name);
    await launchRow(page,'alert','c2','203.0.113.66','Block IP · 203.0.113.66');
    await expect(page.getByText(/Supports this capability:/)).toBeVisible();
    await preview(page,targetNames);await capture('02-c2-five-vendor-plan');
    const first=await submit(page);await expect(page.locator('.page-header')).toContainText('Awaiting approval');
    await approve(review,first);await expect(review.locator('.page-header')).toContainText('Succeeded');
    const firstResult=await (await review.request.get('/api/v1/changes/'+first)).json() as Change;
    expect(firstResult.targets).toHaveLength(5);expect(firstResult.targets.every(t=>t.verified)).toBe(true);evidence.push(firstResult);
    await capture('03-c2-five-vendor-verified',review);await rollback(review,first);await expect(review.locator('.page-header')).toContainText('Rolled back');await capture('04-c2-rolled-back',review);
    const partial=await post<Change>(page.request,'/changes',{capability:'network.block_ip',selector:{deviceIds:devices.slice(0,5).map(d=>d.id)},input:{ip:'192.0.2.228'},reason:'Partial failure and drift demonstration',ttl:'1h'});
    proxies[4].fault=true;await approve(review,partial.id);await expect(review.locator('.page-header')).toContainText('Partially failed');await expect(review.getByRole('table',{name:'Device summary'}).getByRole('row',{name:/r12c-secgate/})).toContainText('SF_UPSTREAM_UNAVAILABLE');await capture('05-partial-failure',review);
    proxies[0].fault=true;await rollback(review,partial.id);await expect(review.locator('.page-header')).toContainText('Rollback failed');await capture('06-rollback-drift',review);
    for(const proxy of proxies)proxy.fault=false;
    await rollback(review,partial.id,true);await expect(review.locator('.page-header')).toContainText('Rolled back');await expect(review.getByRole('table',{name:'Device summary'}).getByRole('row',{name:/r12c-safeline/})).not.toContainText('Failed');await capture('07-recovered-rollback',review);
    for(const [capability,action,parameters] of [
      ['host.isolate','Isolate host · linux-node-00',{Mode:'network'}],
      ['endpoint.scan','Scan endpoint · linux-node-00',{}],
    ] as const){
      await launchRow(page,'asset','host','linux-node-00',action);await preview(page,[devices[5].name],parameters);
      await expect(page.getByText('Irreversible',{exact:true})).toBeVisible();
      await capture(capability==='host.isolate'?'08-isolate-irreversible-plan':'09-scan-submission-plan');
      const id=await submit(page);await approve(review,id);await expect(review.locator('.page-header')).toContainText('Succeeded');
      const result=await (await review.request.get('/api/v1/changes/'+id)).json() as Change;expect(result.targets[0].verified).toBe(false);evidence.push({capability,id,verified:false});
    }
    await launchRow(page,'asset','account','account_id=sf-user-10','Kick out account sessions · sf-user-10');
    await preview(page,[devices[6].name]);await capture('10-account-kickout-plan');
    const kickout=await submit(page);await approve(review,kickout);await expect(review.locator('.page-header')).toContainText('Succeeded');
    for(const capability of ['network.address_group.add_member','network.address_group.remove_member']){
      await page.goto('/response?capability='+capability);await preview(page,[devices[0].name],{'Group ID or name':'17','Member IP or CIDR':'192.0.2.229'});
      const id=await submit(page);await expect(page.locator('.page-header')).toContainText('Succeeded');
      if(capability.endsWith('remove_member')){await capture('11-group-member-removed');await rollback(page,id);await expect(page.locator('.page-header')).toContainText('Rolled back');await capture('12-group-member-restored');}
    }
    await page.evaluate(()=>{localStorage.setItem('secfabric-language','zh-CN');localStorage.setItem('secfabric-theme','dark');});
    await page.goto('/devices/'+devices[5].id);
    await page.evaluate(()=>{localStorage.setItem('secfabric-language','zh-CN');localStorage.setItem('secfabric-theme','dark');});
    await page.reload();
    await page.getByRole('tab',{name:/Capabilities and data support|能力与数据支持/}).click();
    await page.setViewportSize({width:390,height:844});await capture('13-support-mobile');
  }finally{
    for(const proxy of proxies){proxy.server.closeAllConnections();await new Promise<void>(done=>proxy.server.close(()=>done()));}
    await Promise.all(mocks.map(stopMock));await reviewContext.close();
    await writeFile(resolve(directory,'manifest.json'),JSON.stringify({shots,errors,evidence,mocks:mocks.map(m=>({id:m.id,url:m.url,stopped:m.process.exitCode!==null||m.process.signalCode!==null}))},null,2)+'\n');
  }
});
