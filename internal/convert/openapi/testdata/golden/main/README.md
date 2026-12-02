Mutation capabilities require explicit x-sf-target annotations (D16). Converted operations alone do not enable governed responses; review and annotate capability targets before adding bindings. Target kinds are never inferred from parameter names.

# demo-firewall

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

Kinds are inferred from HTTP methods; mutation operations are L2 and require review. Credentials and base_url are configured per device. No device was contacted during conversion.
