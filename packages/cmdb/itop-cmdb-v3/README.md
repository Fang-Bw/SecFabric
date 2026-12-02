# iTop CMDB 3.1+

只读资产归属接入；Read-only iTop 3.1+ package using REST/JSON **1.3**, independently authored from official public documentation. Laboratory results on iTop 3.2.2 are listed below.

## Connection and permissions

Set `base_url` to the iTop installation URL (including its installation subdirectory, if any). Password mode sends `auth_user` / secret `auth_pwd` in the POST form. Token mode sends secret `token` as `Auth-Token`, without password form fields. iTop 3.1+ must enable token/rest-token authentication. Use a dedicated account with REST Services User and bulk-read permission for Server, VirtualMachine, ApplicationSolution, Contact and lnkContactToFunctionalCI, restricted to intended organizations. Tokens must include REST scope; no write permission is needed. Use HTTPS.

## Protocol and field sources

Every request is `POST /webservices/rest.php?version=1.3` with `application/x-www-form-urlencoded` and a `json_data` JSON string. The operation is `core/get`; `key` is an OQL SELECT and `output_fields` is explicit. The response's object map becomes an item array; object `key`/`class` supply CI ID/class. Field evidence is per target; see the laboratory section.

| Facts | Mapping | Official source |
| --- | --- | --- |
| `core/get`, OQL keys, `objects`, `key`, `class`, `fields`, `code` | protocol and IDs | [REST/JSON 3.1 documentation](https://www.itophub.io/wiki/page?id=3_1_0:advancedtopics:rest_json) |
| Server / VirtualMachine `name`, `managementip`, `osfamily_name`; inherited `org_id`, `organization_name`, `business_criticity` | host name, management IP, OS, high/medium/low criticality; organization kept raw | [CMDB model](https://www.itophub.io/wiki/page?id=3_1_0:datamodel:itop-config-mgmt), [Ansible attribute mapping](https://www.itophub.io/wiki/page?id=extensions:combodo-ansible-data-collector), [vSphere attribute mapping](https://www.itophub.io/wiki/page?id=extensions:vsphere-data-collector), [3.1 migration field notes](https://www.itophub.io/wiki/page?id=3_1_0:install:migration_notes) |
| ApplicationSolution `name` and inherited CI fields | business ID/name and criticality | [Application Solution model](https://www.itophub.io/wiki/page?id=3_1_0:datamodel:itop-config-mgmt#application_solution) |
| lnkContactToFunctionalCI `functionalci_id`, `contact_id`; Contact `friendlyname`, `name`, `email`, concrete class | contacts with Person/Team identity | [Contact relationship OQL](https://www.itophub.io/wiki/page?id=2_7_0:admin:notifications), [Person / Team model](https://www.itophub.io/wiki/page?id=3_1_0:datamodel:itop-config-mgmt#contacts) |
| `Auth-Token`, token scope and account requirements | token authentication | [Authentication by Token](https://www.itophub.io/wiki/page?id=published-extensions:authent-token) |

`asset.lookup` applies all supplied selectors with AND to Server and VirtualMachine, then loads contact links and contacts. Unknown candidates produce no enrichment requests. The core relationship does not identify a primary owner: linked Person/Team records are returned in contacts, with owner/owner_group empty. Organization is not equated to department; business_name and environment remain empty when unavailable. Criticality outside the documented high/medium/low enum is omitted from lookup and normalized to null in datasets. The package does not infer attribution from ordering.

## REST 1.3 limits and uncovered features

The official change history introduces `limit` / `page` in **REST 1.4**. This package pins 1.3 and deliberately sends neither parameter. Responses are bounded to 4 MiB and normalized results to 5,000 rows; oversize responses fail or are marked truncated by the executor, never reported as a complete inventory. Configure `organization_id` to partition the inventory and use separate devices per organization/class when necessary. Health/probe checks authenticated Server readability, not a product-version claim.

Only built-in fields are mapped. Custom fields, TeemIP's replacement IP model, application-to-host relationship inference, documents/blobs and write operations are outside scope. No `*_list` expansion is requested because it can recursively retrieve large linked objects. State event_time is collection time; a missing vendor update timestamp is not invented. Self-written mocks reject REST 1.4 pagination keys and check forms, authentication, OQL and output-field selection. Offline cases test normalization and negative results; Go integration tests verify full forms.

## 实验室验证 / Laboratory verification

iTop 3.2.2：资产只读验证；联系人关联为空，依赖联系人读取未执行，字段覆盖有限。

iTop 3.2.2 readonly asset verification; empty contact links left dependent contact enrichment unexecuted.

实例的组织名称字段为 `organization_name`，原 `org_name` 被 REST 拒绝；操作、黄金用例与严格 mock 已同步。11 个用例中 10 个执行通过，1 个依赖联系人用例因空关联未执行；额外空集合查询验证 Contact 请求契约。Password 认证已验证，Token 模式未验证。

The live model uses `organization_name`. Contact requests with no matches verify the envelope only; populated contact enrichment and token authentication remain untested.
