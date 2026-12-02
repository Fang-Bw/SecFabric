All four native operations have independently authored fixtures. `reference.endpointBindings` maps the required `skyeye_domain` field to the recording URL. The preissued staff identity and CSRF credential path remains explicit; no external endpoint is contacted.

The shared tool prepares the fixture’s exact dependency pins in a dedicated cache before the offline, isolated run. Its complete observations and verdicts are retained in `report.json`. Cache-buster, header and output differences remain visible: no request/output masks or reference implementation changes are added.
