# 能力字典 v1

由 `GOTOOLCHAIN=local go run ./tools/capability` 从内置 YAML 生成，请勿手改。

## allowlist.read · 读取白名单 / Read allowlist

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "target": {
      "title": "Target",
      "type": "string",
      "x-sf-title": {
        "en": "Target",
        "zh": "目标"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "target"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "expiresAt": {
            "title": "Expires at",
            "type": [
              "string",
              "null"
            ],
            "x-sf-title": {
              "en": "Expires at",
              "zh": "过期时间"
            }
          },
          "kind": {
            "enum": [
              "ip",
              "cidr",
              "domain"
            ],
            "title": "Kind",
            "x-sf-title": {
              "en": "Kind",
              "zh": "类型"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "source": {
            "title": "Source",
            "type": "string",
            "x-sf-title": {
              "en": "Source",
              "zh": "来源"
            }
          },
          "target": {
            "title": "Target",
            "type": "string",
            "x-sf-title": {
              "en": "Target",
              "zh": "目标"
            }
          }
        },
        "required": [
          "target",
          "kind",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "target",
          "kind",
          "expiresAt",
          "source",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## asset.lookup · 资产归属查询 / Asset ownership lookup

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "anyOf": [
    {
      "required": [
        "ip"
      ]
    },
    {
      "required": [
        "hostname"
      ]
    },
    {
      "required": [
        "ci_id"
      ]
    }
  ],
  "description": "Provide at least one of IP address, hostname or CI ID.",
  "properties": {
    "ci_id": {
      "minLength": 1,
      "title": "CI ID",
      "type": "string",
      "x-sf-title": {
        "en": "CI ID",
        "zh": "CI ID"
      }
    },
    "hostname": {
      "minLength": 1,
      "title": "Hostname",
      "type": "string",
      "x-sf-title": {
        "en": "Hostname",
        "zh": "主机名"
      }
    },
    "ip": {
      "anyOf": [
        {
          "format": "ipv4"
        },
        {
          "format": "ipv6"
        }
      ],
      "minLength": 1,
      "title": "IP address",
      "type": "string",
      "x-sf-title": {
        "en": "IP address",
        "zh": "IP 地址"
      }
    }
  },
  "type": "object",
  "x-sf-description": {
    "en": "Provide at least one of IP address, hostname or CI ID.",
    "zh": "IP 地址、主机名或 CI ID 至少填写一项。"
  },
  "x-sf-order": [
    "ip",
    "hostname",
    "ci_id"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "business_name": {
            "title": "Business name",
            "type": "string",
            "x-sf-title": {
              "en": "Business name",
              "zh": "业务名称"
            }
          },
          "ci_class": {
            "title": "CI class",
            "type": "string",
            "x-sf-title": {
              "en": "CI class",
              "zh": "CI 类型"
            }
          },
          "ci_id": {
            "title": "CI ID",
            "type": "string",
            "x-sf-title": {
              "en": "CI ID",
              "zh": "CI ID"
            }
          },
          "contacts": {
            "items": {},
            "title": "Contacts",
            "type": "array",
            "x-sf-title": {
              "en": "Contacts",
              "zh": "联系人"
            }
          },
          "criticality": {
            "enum": [
              "critical",
              "high",
              "medium",
              "low"
            ],
            "title": "Criticality",
            "type": "string",
            "x-sf-title": {
              "en": "Criticality",
              "zh": "重要性"
            }
          },
          "department": {
            "title": "Department",
            "type": "string",
            "x-sf-title": {
              "en": "Department",
              "zh": "部门"
            }
          },
          "environment": {
            "title": "Environment",
            "type": "string",
            "x-sf-title": {
              "en": "Environment",
              "zh": "环境"
            }
          },
          "ips": {
            "items": {
              "type": "string"
            },
            "title": "IP addresses",
            "type": "array",
            "x-sf-title": {
              "en": "IP addresses",
              "zh": "IP 地址"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "owner": {
            "title": "Owner",
            "type": "string",
            "x-sf-title": {
              "en": "Owner",
              "zh": "责任人"
            }
          },
          "owner_group": {
            "title": "Owner group",
            "type": "string",
            "x-sf-title": {
              "en": "Owner group",
              "zh": "负责团队"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          }
        },
        "required": [
          "ci_id",
          "ci_class",
          "name",
          "ips",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "ci_id",
          "ci_class",
          "name",
          "owner",
          "owner_group",
          "department",
          "business_name",
          "environment",
          "criticality",
          "ips",
          "contacts",
          "raw"
        ]
      },
      "title": "Assets",
      "type": "array",
      "x-sf-title": {
        "en": "Assets",
        "zh": "资产"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## blocklist.read · 读取黑名单 / Read blocklist

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "target": {
      "title": "Target",
      "type": "string",
      "x-sf-title": {
        "en": "Target",
        "zh": "目标"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "target"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "expiresAt": {
            "title": "Expires at",
            "type": [
              "string",
              "null"
            ],
            "x-sf-title": {
              "en": "Expires at",
              "zh": "过期时间"
            }
          },
          "kind": {
            "enum": [
              "ip",
              "cidr",
              "domain"
            ],
            "title": "Kind",
            "x-sf-title": {
              "en": "Kind",
              "zh": "类型"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "source": {
            "title": "Source",
            "type": "string",
            "x-sf-title": {
              "en": "Source",
              "zh": "来源"
            }
          },
          "target": {
            "title": "Target",
            "type": "string",
            "x-sf-title": {
              "en": "Target",
              "zh": "目标"
            }
          }
        },
        "required": [
          "target",
          "kind",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "target",
          "kind",
          "expiresAt",
          "source",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## device.health · 设备健康 / Device health

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {},
  "required": [],
  "type": "object",
  "x-sf-order": []
}
```

### 输出 / Output

```json
{
  "properties": {
    "raw": {
      "title": "Raw data",
      "x-sf-title": {
        "en": "Raw data",
        "zh": "原始数据"
      }
    },
    "status": {
      "title": "Status",
      "type": "string",
      "x-sf-title": {
        "en": "Status",
        "zh": "状态"
      }
    },
    "version": {
      "title": "Version",
      "type": "string",
      "x-sf-title": {
        "en": "Version",
        "zh": "版本"
      }
    }
  },
  "required": [
    "status",
    "version",
    "raw"
  ],
  "type": "object",
  "x-sf-order": [
    "status",
    "version",
    "raw"
  ]
}
```

## device.status.read · 读取设备运行状态 / Read device status

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {},
  "required": [],
  "type": "object",
  "x-sf-order": []
}
```

### 输出 / Output

```json
{
  "properties": {
    "cpu": {
      "maximum": 100,
      "minimum": 0,
      "title": "CPU usage",
      "type": "number",
      "x-sf-title": {
        "en": "CPU usage",
        "zh": "CPU 使用率"
      }
    },
    "disk": {
      "maximum": 100,
      "minimum": 0,
      "title": "Disk usage",
      "type": "number",
      "x-sf-title": {
        "en": "Disk usage",
        "zh": "磁盘使用率"
      }
    },
    "ha": {
      "properties": {
        "mode": {
          "title": "Mode",
          "type": "string",
          "x-sf-title": {
            "en": "Mode",
            "zh": "模式"
          }
        },
        "peer": {
          "title": "Peer",
          "type": "string",
          "x-sf-title": {
            "en": "Peer",
            "zh": "对端"
          }
        },
        "status": {
          "title": "Status",
          "type": "string",
          "x-sf-title": {
            "en": "Status",
            "zh": "状态"
          }
        }
      },
      "title": "High availability",
      "type": "object",
      "x-sf-order": [
        "mode",
        "status",
        "peer"
      ],
      "x-sf-title": {
        "en": "High availability",
        "zh": "高可用"
      }
    },
    "interfaces": {
      "items": {
        "properties": {
          "ip": {
            "title": "IP address",
            "type": "string",
            "x-sf-title": {
              "en": "IP address",
              "zh": "IP 地址"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "rxBytes": {
            "minimum": 0,
            "title": "Received bytes",
            "type": "integer",
            "x-sf-title": {
              "en": "Received bytes",
              "zh": "接收字节"
            }
          },
          "status": {
            "title": "Status",
            "type": "string",
            "x-sf-title": {
              "en": "Status",
              "zh": "状态"
            }
          },
          "txBytes": {
            "minimum": 0,
            "title": "Sent bytes",
            "type": "integer",
            "x-sf-title": {
              "en": "Sent bytes",
              "zh": "发送字节"
            }
          }
        },
        "required": [
          "name",
          "status"
        ],
        "type": "object",
        "x-sf-order": [
          "name",
          "status",
          "ip",
          "rxBytes",
          "txBytes"
        ]
      },
      "title": "Interfaces",
      "type": "array",
      "x-sf-title": {
        "en": "Interfaces",
        "zh": "网络接口"
      }
    },
    "license": {
      "properties": {
        "expiresAt": {
          "title": "Expires at",
          "type": [
            "string",
            "null"
          ],
          "x-sf-title": {
            "en": "Expires at",
            "zh": "到期时间"
          }
        },
        "status": {
          "title": "Status",
          "type": "string",
          "x-sf-title": {
            "en": "Status",
            "zh": "状态"
          }
        }
      },
      "title": "License",
      "type": "object",
      "x-sf-order": [
        "status",
        "expiresAt"
      ],
      "x-sf-title": {
        "en": "License",
        "zh": "许可证"
      }
    },
    "memory": {
      "maximum": 100,
      "minimum": 0,
      "title": "Memory usage",
      "type": "number",
      "x-sf-title": {
        "en": "Memory usage",
        "zh": "内存使用率"
      }
    },
    "sessions": {
      "minimum": 0,
      "title": "Sessions",
      "type": "integer",
      "x-sf-title": {
        "en": "Sessions",
        "zh": "会话数"
      }
    },
    "uptime": {
      "minimum": 0,
      "title": "Uptime (seconds)",
      "type": "integer",
      "x-sf-title": {
        "en": "Uptime (seconds)",
        "zh": "运行时间（秒）"
      }
    },
    "version": {
      "title": "Version",
      "type": "string",
      "x-sf-title": {
        "en": "Version",
        "zh": "版本"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "cpu",
    "memory",
    "disk",
    "sessions",
    "uptime",
    "version",
    "license",
    "ha",
    "interfaces"
  ]
}
```

## endpoint.scan · 终端扫描 / Scan endpoint

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "host": {
      "minLength": 1,
      "title": "Host",
      "type": "string",
      "x-sf-target": "host",
      "x-sf-title": {
        "en": "Host",
        "zh": "主机"
      }
    },
    "mode": {
      "default": "quick_scan",
      "enum": [
        "quick_scan",
        "full_scan"
      ],
      "minLength": 1,
      "title": "Scan mode",
      "type": "string",
      "x-sf-title": {
        "en": "Scan mode",
        "zh": "扫描模式"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "host",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "host",
    "mode",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## host.isolate · 隔离主机 / Isolate host

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "host": {
      "minLength": 1,
      "title": "Host",
      "type": "string",
      "x-sf-target": "host",
      "x-sf-title": {
        "en": "Host",
        "zh": "主机"
      }
    },
    "mode": {
      "minLength": 1,
      "title": "Mode",
      "type": "string",
      "x-sf-title": {
        "en": "Mode",
        "zh": "模式"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "ttl": {
      "default": "24h",
      "format": "sf-duration",
      "minLength": 1,
      "title": "Time to live",
      "type": "string",
      "x-sf-title": {
        "en": "Time to live",
        "zh": "有效期"
      }
    }
  },
  "required": [
    "host",
    "mode",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "host",
    "mode",
    "ttl",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## host.isolation.read · 读取主机隔离状态 / Read host isolation state

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "host": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "host"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "host": {
            "title": "Host",
            "type": "string",
            "x-sf-title": {
              "en": "Host",
              "zh": "主机"
            }
          },
          "isolated": {
            "title": "Isolated",
            "type": "boolean",
            "x-sf-title": {
              "en": "Isolated",
              "zh": "已隔离"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "reason": {
            "title": "Reason",
            "type": "string",
            "x-sf-title": {
              "en": "Reason",
              "zh": "原因"
            }
          },
          "since": {
            "title": "Since",
            "type": [
              "string",
              "null"
            ],
            "x-sf-title": {
              "en": "Since",
              "zh": "开始时间"
            }
          }
        },
        "required": [
          "host",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "host",
          "isolated",
          "since",
          "reason",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## host.release · 释放主机 / Release host

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "host": {
      "minLength": 1,
      "title": "Host",
      "type": "string",
      "x-sf-target": "host",
      "x-sf-title": {
        "en": "Host",
        "zh": "主机"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "host",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "host",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## identity.session.kickout · 账号会话下线 / Kick out account sessions

类型：`mutation`；风险：`L2`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "account": {
      "minLength": 1,
      "title": "Account identifier",
      "type": "string",
      "x-sf-target": "opaque",
      "x-sf-title": {
        "en": "Account identifier",
        "zh": "账号标识"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "account",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "account",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## lb.gslb.read · 读取全局负载均衡 / Read global server load balancing

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "domain": {
            "title": "Domain",
            "type": "string",
            "x-sf-title": {
              "en": "Domain",
              "zh": "域名"
            }
          },
          "pools": {
            "items": {
              "properties": {
                "members": {
                  "items": {
                    "properties": {
                      "server": {
                        "title": "Server",
                        "type": "string",
                        "x-sf-title": {
                          "en": "Server",
                          "zh": "服务器"
                        }
                      },
                      "vs_address": {
                        "title": "Virtual server address",
                        "type": "string",
                        "x-sf-title": {
                          "en": "Virtual server address",
                          "zh": "虚拟服务地址"
                        }
                      },
                      "vs_port": {
                        "title": "Virtual server port",
                        "type": "string",
                        "x-sf-title": {
                          "en": "Virtual server port",
                          "zh": "虚拟服务端口"
                        }
                      }
                    },
                    "type": "object",
                    "x-sf-order": [
                      "server",
                      "vs_address",
                      "vs_port"
                    ]
                  },
                  "title": "Pool members",
                  "type": "array",
                  "x-sf-title": {
                    "en": "Pool members",
                    "zh": "池成员"
                  }
                },
                "name": {
                  "title": "Pool name",
                  "type": "string",
                  "x-sf-title": {
                    "en": "Pool name",
                    "zh": "池名称"
                  }
                }
              },
              "type": "object",
              "x-sf-order": [
                "name",
                "members"
              ]
            },
            "title": "Pools",
            "type": "array",
            "x-sf-title": {
              "en": "Pools",
              "zh": "池"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "record_type": {
            "title": "Record type",
            "type": "string",
            "x-sf-title": {
              "en": "Record type",
              "zh": "记录类型"
            }
          }
        },
        "type": "object",
        "x-sf-order": [
          "domain",
          "record_type",
          "pools",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## lb.virtual_server.read · 读取负载均衡虚拟服务 / Read load balancer virtual servers

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "enabled": {
            "title": "Enabled",
            "type": "boolean",
            "x-sf-title": {
              "en": "Enabled",
              "zh": "已启用"
            }
          },
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "members": {
            "items": {
              "properties": {
                "address": {
                  "title": "Address",
                  "type": "string",
                  "x-sf-title": {
                    "en": "Address",
                    "zh": "地址"
                  }
                },
                "port": {
                  "title": "Port",
                  "type": "string",
                  "x-sf-title": {
                    "en": "Port",
                    "zh": "端口"
                  }
                },
                "state": {
                  "title": "State",
                  "type": "string",
                  "x-sf-title": {
                    "en": "State",
                    "zh": "状态"
                  }
                }
              },
              "type": "object",
              "x-sf-order": [
                "address",
                "port",
                "state"
              ]
            },
            "title": "Pool members",
            "type": "array",
            "x-sf-title": {
              "en": "Pool members",
              "zh": "池成员"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "pool": {
            "title": "Pool",
            "type": "string",
            "x-sf-title": {
              "en": "Pool",
              "zh": "池"
            }
          },
          "protocol": {
            "title": "Protocol",
            "type": "string",
            "x-sf-title": {
              "en": "Protocol",
              "zh": "协议"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "snat": {
            "title": "Source NAT",
            "type": "string",
            "x-sf-title": {
              "en": "Source NAT",
              "zh": "源地址转换"
            }
          },
          "vs_address": {
            "title": "Virtual server address",
            "type": "string",
            "x-sf-title": {
              "en": "Virtual server address",
              "zh": "虚拟服务地址"
            }
          },
          "vs_port": {
            "title": "Virtual server port",
            "type": "string",
            "x-sf-title": {
              "en": "Virtual server port",
              "zh": "虚拟服务端口"
            }
          }
        },
        "type": "object",
        "x-sf-order": [
          "id",
          "name",
          "vs_address",
          "vs_port",
          "protocol",
          "enabled",
          "pool",
          "members",
          "snat",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## network.address_group.add_member · 添加地址组成员 / Add address group member

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "group": {
      "minLength": 1,
      "title": "Group ID or name",
      "type": "string",
      "x-sf-title": {
        "en": "Group ID or name",
        "zh": "组 ID 或名称"
      }
    },
    "member": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "Member IP or CIDR",
      "type": "string",
      "x-sf-target": "ip-or-cidr",
      "x-sf-title": {
        "en": "Member IP or CIDR",
        "zh": "成员 IP 或网段"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "group",
    "member",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "group",
    "member",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.address_group.read · 读取地址组 / Read address groups

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "members": {
            "items": {
              "type": "string"
            },
            "title": "Members",
            "type": "array",
            "x-sf-title": {
              "en": "Members",
              "zh": "成员"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          }
        },
        "required": [
          "id",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "id",
          "name",
          "members",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## network.address_group.remove_member · 移除地址组成员 / Remove address group member

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "group": {
      "minLength": 1,
      "title": "Group ID or name",
      "type": "string",
      "x-sf-title": {
        "en": "Group ID or name",
        "zh": "组 ID 或名称"
      }
    },
    "member": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "Member IP or CIDR",
      "type": "string",
      "x-sf-target": "ip-or-cidr",
      "x-sf-title": {
        "en": "Member IP or CIDR",
        "zh": "成员 IP 或网段"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "group",
    "member",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "group",
    "member",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.block_domain · 封禁域名 / Block domain

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "domain": {
      "format": "hostname",
      "minLength": 1,
      "title": "Domain",
      "type": "string",
      "x-sf-target": "domain",
      "x-sf-title": {
        "en": "Domain",
        "zh": "域名"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "ttl": {
      "default": "24h",
      "format": "sf-duration",
      "minLength": 1,
      "title": "Time to live",
      "type": "string",
      "x-sf-title": {
        "en": "Time to live",
        "zh": "有效期"
      }
    }
  },
  "required": [
    "domain",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "domain",
    "ttl",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.block_ip · 封禁 IP / Block IP

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "ip": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "IP address or CIDR",
      "type": "string",
      "x-sf-target": "ip-or-cidr",
      "x-sf-title": {
        "en": "IP address or CIDR",
        "zh": "IP 地址或网段"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "ttl": {
      "default": "24h",
      "format": "sf-duration",
      "minLength": 1,
      "title": "Time to live",
      "type": "string",
      "x-sf-title": {
        "en": "Time to live",
        "zh": "有效期"
      }
    }
  },
  "required": [
    "ip",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "ip",
    "ttl",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.nat.read · 读取 NAT 规则 / Read NAT rules

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "enabled": {
            "title": "Enabled",
            "type": "boolean",
            "x-sf-title": {
              "en": "Enabled",
              "zh": "已启用"
            }
          },
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "nat_type": {
            "enum": [
              "dnat",
              "snat",
              "static",
              "pat"
            ],
            "title": "NAT type",
            "type": "string",
            "x-sf-title": {
              "en": "NAT type",
              "zh": "NAT 类型"
            }
          },
          "orig_dst": {
            "items": {
              "type": "string"
            },
            "title": "Original destination addresses",
            "type": "array",
            "x-sf-title": {
              "en": "Original destination addresses",
              "zh": "原始目的地址"
            }
          },
          "orig_service": {
            "title": "Original service",
            "type": "string",
            "x-sf-title": {
              "en": "Original service",
              "zh": "原始服务"
            }
          },
          "orig_src": {
            "items": {
              "type": "string"
            },
            "title": "Original source addresses",
            "type": "array",
            "x-sf-title": {
              "en": "Original source addresses",
              "zh": "原始源地址"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "xlate_dst": {
            "title": "Translated destination",
            "type": "string",
            "x-sf-title": {
              "en": "Translated destination",
              "zh": "转换后目的地址"
            }
          },
          "xlate_port": {
            "title": "Translated port",
            "type": "string",
            "x-sf-title": {
              "en": "Translated port",
              "zh": "转换后端口"
            }
          },
          "xlate_src": {
            "title": "Translated source",
            "type": "string",
            "x-sf-title": {
              "en": "Translated source",
              "zh": "转换后源地址"
            }
          },
          "zones": {
            "items": {
              "type": "string"
            },
            "title": "Zones",
            "type": "array",
            "x-sf-title": {
              "en": "Zones",
              "zh": "区域"
            }
          }
        },
        "type": "object",
        "x-sf-order": [
          "id",
          "name",
          "nat_type",
          "enabled",
          "orig_src",
          "orig_dst",
          "orig_service",
          "xlate_src",
          "xlate_dst",
          "xlate_port",
          "zones",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## network.policy.read · 读取网络策略 / Read network policies

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "action": {
            "description": "Normalized values are allow, deny, drop, reject, or other. Existing vendor action values remain accepted.",
            "title": "Action",
            "type": "string",
            "x-sf-description": {
              "en": "Normalized values are allow, deny, drop, reject, or other. Existing vendor action values remain accepted.",
              "zh": "标准动作取值为 allow、deny、drop、reject、other；保留对已有厂商动作值的兼容。"
            },
            "x-sf-title": {
              "en": "Action",
              "zh": "动作"
            }
          },
          "description": {
            "title": "Description",
            "type": "string",
            "x-sf-title": {
              "en": "Description",
              "zh": "描述"
            }
          },
          "destinations": {
            "items": {
              "type": "string"
            },
            "title": "Destinations",
            "type": "array",
            "x-sf-title": {
              "en": "Destinations",
              "zh": "目的地址"
            }
          },
          "dst_zones": {
            "items": {
              "type": "string"
            },
            "title": "Destination zones",
            "type": "array",
            "x-sf-title": {
              "en": "Destination zones",
              "zh": "目的区域"
            }
          },
          "enabled": {
            "title": "Enabled",
            "type": "boolean",
            "x-sf-title": {
              "en": "Enabled",
              "zh": "已启用"
            }
          },
          "hit_count": {
            "title": "Hit count",
            "type": "integer",
            "x-sf-title": {
              "en": "Hit count",
              "zh": "命中次数"
            }
          },
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "seq": {
            "title": "Rule sequence",
            "type": "integer",
            "x-sf-title": {
              "en": "Rule sequence",
              "zh": "规则顺序"
            }
          },
          "services": {
            "items": {
              "type": "string"
            },
            "title": "Services",
            "type": "array",
            "x-sf-title": {
              "en": "Services",
              "zh": "服务"
            }
          },
          "sources": {
            "items": {
              "type": "string"
            },
            "title": "Sources",
            "type": "array",
            "x-sf-title": {
              "en": "Sources",
              "zh": "源地址"
            }
          },
          "src_zones": {
            "items": {
              "type": "string"
            },
            "title": "Source zones",
            "type": "array",
            "x-sf-title": {
              "en": "Source zones",
              "zh": "源区域"
            }
          }
        },
        "required": [
          "id",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "id",
          "name",
          "enabled",
          "action",
          "sources",
          "destinations",
          "services",
          "seq",
          "src_zones",
          "dst_zones",
          "hit_count",
          "description",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## network.session.block · 阻断网络会话 / Block network session

类型：`mutation`；风险：`L2`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "destination": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "Destination IP",
      "type": "string",
      "x-sf-target": "ip",
      "x-sf-title": {
        "en": "Destination IP",
        "zh": "目标 IP"
      }
    },
    "destinationPort": {
      "maximum": 65535,
      "minimum": 1,
      "title": "Destination port",
      "type": "integer",
      "x-sf-title": {
        "en": "Destination port",
        "zh": "目标端口"
      }
    },
    "ip": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "Source IP",
      "type": "string",
      "x-sf-target": "ip",
      "x-sf-title": {
        "en": "Source IP",
        "zh": "源 IP"
      }
    },
    "protocol": {
      "maximum": 255,
      "minimum": 1,
      "title": "Protocol number",
      "type": "integer",
      "x-sf-title": {
        "en": "Protocol number",
        "zh": "协议号"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "sourcePort": {
      "maximum": 65535,
      "minimum": 1,
      "title": "Source port",
      "type": "integer",
      "x-sf-title": {
        "en": "Source port",
        "zh": "源端口"
      }
    }
  },
  "required": [
    "ip",
    "reason",
    "destination",
    "protocol",
    "sourcePort",
    "destinationPort"
  ],
  "type": "object",
  "x-sf-order": [
    "ip",
    "reason",
    "destination",
    "protocol",
    "sourcePort",
    "destinationPort"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.unblock_domain · 解封域名 / Unblock domain

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "domain": {
      "format": "hostname",
      "minLength": 1,
      "title": "Domain",
      "type": "string",
      "x-sf-target": "domain",
      "x-sf-title": {
        "en": "Domain",
        "zh": "域名"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "domain",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "domain",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## network.unblock_ip · 解封 IP / Unblock IP

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "ip": {
      "format": "sf-ip-or-cidr",
      "minLength": 1,
      "title": "IP address or CIDR",
      "type": "string",
      "x-sf-target": "ip-or-cidr",
      "x-sf-title": {
        "en": "IP address or CIDR",
        "zh": "IP 地址或网段"
      }
    },
    "reason": {
      "minLength": 1,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    }
  },
  "required": [
    "ip",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "ip",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## ticket.close · 关闭工单 / Close ticket

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "reason": {
      "maxLength": 4096,
      "minLength": 4,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "resolution": {
      "minLength": 1,
      "title": "Resolution",
      "type": "string",
      "x-sf-title": {
        "en": "Resolution",
        "zh": "解决说明"
      }
    },
    "ticket_id": {
      "minLength": 1,
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    }
  },
  "required": [
    "ticket_id",
    "resolution",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id",
    "resolution",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "additionalProperties": false,
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## ticket.comment · 追加评论 / Add ticket comment

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "body": {
      "minLength": 1,
      "title": "Comment",
      "type": "string",
      "x-sf-title": {
        "en": "Comment",
        "zh": "评论"
      }
    },
    "reason": {
      "maxLength": 4096,
      "minLength": 4,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "ticket_id": {
      "minLength": 1,
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    },
    "visibility": {
      "default": "internal",
      "enum": [
        "internal",
        "public"
      ],
      "title": "Visibility",
      "type": "string",
      "x-sf-title": {
        "en": "Visibility",
        "zh": "可见范围"
      }
    }
  },
  "required": [
    "ticket_id",
    "body",
    "visibility",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id",
    "body",
    "visibility",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "additionalProperties": false,
  "properties": {
    "comment_id": {
      "title": "Comment ID",
      "type": "string",
      "x-sf-title": {
        "en": "Comment ID",
        "zh": "评论 ID"
      }
    }
  },
  "required": [
    "comment_id"
  ],
  "type": "object",
  "x-sf-order": [
    "comment_id"
  ]
}
```

## ticket.create · 创建工单 / Create ticket

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "assets": {
      "items": {
        "type": "string"
      },
      "title": "Related assets",
      "type": "array",
      "x-sf-title": {
        "en": "Related assets",
        "zh": "关联资产"
      }
    },
    "assignee": {
      "title": "Assignee",
      "type": "string",
      "x-sf-title": {
        "en": "Assignee",
        "zh": "处理人"
      }
    },
    "assignment_group": {
      "title": "Assignment group",
      "type": "string",
      "x-sf-title": {
        "en": "Assignment group",
        "zh": "处理组"
      }
    },
    "category": {
      "title": "Category",
      "type": "string",
      "x-sf-title": {
        "en": "Category",
        "zh": "分类"
      }
    },
    "description": {
      "title": "Description",
      "type": "string",
      "x-sf-title": {
        "en": "Description",
        "zh": "描述"
      }
    },
    "external_ref": {
      "title": "External reference",
      "type": "string",
      "x-sf-title": {
        "en": "External reference",
        "zh": "外部引用"
      }
    },
    "priority": {
      "enum": [
        "p1",
        "p2",
        "p3",
        "p4"
      ],
      "title": "Priority",
      "type": "string",
      "x-sf-title": {
        "en": "Priority",
        "zh": "优先级"
      }
    },
    "reason": {
      "maxLength": 4096,
      "minLength": 4,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "requester": {
      "title": "Requester",
      "type": "string",
      "x-sf-title": {
        "en": "Requester",
        "zh": "请求人"
      }
    },
    "title": {
      "minLength": 1,
      "title": "Title",
      "type": "string",
      "x-sf-title": {
        "en": "Title",
        "zh": "标题"
      }
    },
    "type": {
      "enum": [
        "incident",
        "service_request",
        "change",
        "problem",
        "task"
      ],
      "title": "Ticket type",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket type",
        "zh": "工单类型"
      }
    }
  },
  "required": [
    "title",
    "description",
    "priority",
    "type",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "title",
    "description",
    "priority",
    "type",
    "category",
    "assignment_group",
    "assignee",
    "requester",
    "assets",
    "external_ref",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "additionalProperties": false,
  "properties": {
    "number": {
      "title": "Ticket number",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket number",
        "zh": "工单号"
      }
    },
    "ticket_id": {
      "minLength": 1,
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    },
    "url": {
      "title": "Ticket URL",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket URL",
        "zh": "工单链接"
      }
    }
  },
  "required": [
    "ticket_id",
    "number",
    "url"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id",
    "number",
    "url"
  ]
}
```

## ticket.read · 读取工单 / Read ticket

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "ticket_id": {
      "minLength": 1,
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    }
  },
  "required": [
    "ticket_id"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id"
  ]
}
```

### 输出 / Output

```json
{
  "additionalProperties": true,
  "properties": {
    "assignee": {
      "title": "Assignee",
      "type": "string",
      "x-sf-title": {
        "en": "Assignee",
        "zh": "处理人"
      }
    },
    "assignment_group": {
      "title": "Assignment group",
      "type": "string",
      "x-sf-title": {
        "en": "Assignment group",
        "zh": "处理组"
      }
    },
    "category": {
      "title": "Category",
      "type": "string",
      "x-sf-title": {
        "en": "Category",
        "zh": "分类"
      }
    },
    "created_time": {
      "title": "Created time",
      "type": "string",
      "x-sf-title": {
        "en": "Created time",
        "zh": "创建时间"
      }
    },
    "external_ref": {
      "title": "External reference",
      "type": "string",
      "x-sf-title": {
        "en": "External reference",
        "zh": "外部引用"
      }
    },
    "priority": {
      "title": "Priority",
      "type": "string",
      "x-sf-title": {
        "en": "Priority",
        "zh": "优先级"
      }
    },
    "priority_raw": {
      "title": "Original priority",
      "type": "string",
      "x-sf-title": {
        "en": "Original priority",
        "zh": "原始优先级"
      }
    },
    "raw": {
      "additionalProperties": true,
      "title": "Raw record",
      "type": "object",
      "x-sf-title": {
        "en": "Raw record",
        "zh": "原始记录"
      }
    },
    "related_assets": {
      "items": {
        "type": "string"
      },
      "title": "Related assets",
      "type": "array",
      "x-sf-title": {
        "en": "Related assets",
        "zh": "关联资产"
      }
    },
    "requester": {
      "title": "Requester",
      "type": "string",
      "x-sf-title": {
        "en": "Requester",
        "zh": "请求人"
      }
    },
    "resolved_time": {
      "title": "Resolved time",
      "type": "string",
      "x-sf-title": {
        "en": "Resolved time",
        "zh": "解决时间"
      }
    },
    "status": {
      "title": "Status",
      "type": "string",
      "x-sf-title": {
        "en": "Status",
        "zh": "状态"
      }
    },
    "status_raw": {
      "title": "Original status",
      "type": "string",
      "x-sf-title": {
        "en": "Original status",
        "zh": "原始状态"
      }
    },
    "ticket_id": {
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    },
    "ticket_number": {
      "title": "Ticket number",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket number",
        "zh": "工单号"
      }
    },
    "title": {
      "title": "Title",
      "type": "string",
      "x-sf-title": {
        "en": "Title",
        "zh": "标题"
      }
    },
    "updated_time": {
      "title": "Updated time",
      "type": "string",
      "x-sf-title": {
        "en": "Updated time",
        "zh": "更新时间"
      }
    },
    "url": {
      "title": "Ticket URL",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket URL",
        "zh": "工单链接"
      }
    }
  },
  "required": [
    "ticket_id",
    "raw"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id",
    "ticket_number",
    "title",
    "status",
    "status_raw",
    "priority",
    "priority_raw",
    "assignee",
    "assignment_group",
    "requester",
    "category",
    "related_assets",
    "created_time",
    "updated_time",
    "resolved_time",
    "url",
    "external_ref",
    "raw"
  ]
}
```

## ticket.update · 更新工单 / Update ticket

类型：`mutation`；风险：`L1`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "assignee": {
      "title": "Assignee",
      "type": "string",
      "x-sf-title": {
        "en": "Assignee",
        "zh": "处理人"
      }
    },
    "assignment_group": {
      "title": "Assignment group",
      "type": "string",
      "x-sf-title": {
        "en": "Assignment group",
        "zh": "处理组"
      }
    },
    "priority": {
      "enum": [
        "p1",
        "p2",
        "p3",
        "p4"
      ],
      "title": "Priority",
      "type": "string",
      "x-sf-title": {
        "en": "Priority",
        "zh": "优先级"
      }
    },
    "reason": {
      "maxLength": 4096,
      "minLength": 4,
      "title": "Reason",
      "type": "string",
      "x-sf-title": {
        "en": "Reason",
        "zh": "原因"
      }
    },
    "ticket_id": {
      "minLength": 1,
      "title": "Ticket ID",
      "type": "string",
      "x-sf-title": {
        "en": "Ticket ID",
        "zh": "工单 ID"
      }
    }
  },
  "required": [
    "ticket_id",
    "reason"
  ],
  "type": "object",
  "x-sf-order": [
    "ticket_id",
    "priority",
    "assignment_group",
    "assignee",
    "reason"
  ]
}
```

### 输出 / Output

```json
{
  "additionalProperties": false,
  "properties": {
    "applied": {
      "title": "Applied",
      "type": "boolean",
      "x-sf-title": {
        "en": "Applied",
        "zh": "已应用"
      }
    }
  },
  "required": [
    "applied"
  ],
  "type": "object",
  "x-sf-order": [
    "applied"
  ]
}
```

## waf.rule.read · 读取 WAF 规则 / Read WAF rules

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "siteId": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "siteId"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "action": {
            "title": "Action",
            "type": "string",
            "x-sf-title": {
              "en": "Action",
              "zh": "动作"
            }
          },
          "enabled": {
            "title": "Enabled",
            "type": "boolean",
            "x-sf-title": {
              "en": "Enabled",
              "zh": "已启用"
            }
          },
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "siteId": {
            "title": "Site ID",
            "type": "string",
            "x-sf-title": {
              "en": "Site ID",
              "zh": "站点 ID"
            }
          }
        },
        "required": [
          "id",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "id",
          "siteId",
          "name",
          "enabled",
          "action",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

## waf.site.read · 读取 WAF 站点 / Read WAF sites

类型：`readonly`；风险：`L0`。

### 输入 / Input

```json
{
  "additionalProperties": false,
  "properties": {
    "name": {
      "title": "Filter",
      "type": "string",
      "x-sf-title": {
        "en": "Filter",
        "zh": "查询条件"
      }
    }
  },
  "required": [],
  "type": "object",
  "x-sf-order": [
    "name"
  ]
}
```

### 输出 / Output

```json
{
  "properties": {
    "items": {
      "items": {
        "properties": {
          "domains": {
            "items": {
              "type": "string"
            },
            "title": "Domains",
            "type": "array",
            "x-sf-title": {
              "en": "Domains",
              "zh": "域名"
            }
          },
          "enabled": {
            "title": "Enabled",
            "type": "boolean",
            "x-sf-title": {
              "en": "Enabled",
              "zh": "已启用"
            }
          },
          "id": {
            "title": "ID",
            "type": "string",
            "x-sf-title": {
              "en": "ID",
              "zh": "ID"
            }
          },
          "listen": {
            "items": {
              "type": "string"
            },
            "title": "Listening addresses",
            "type": "array",
            "x-sf-title": {
              "en": "Listening addresses",
              "zh": "监听地址"
            }
          },
          "name": {
            "title": "Name",
            "type": "string",
            "x-sf-title": {
              "en": "Name",
              "zh": "名称"
            }
          },
          "protocols": {
            "items": {
              "type": "string"
            },
            "title": "Protocols",
            "type": "array",
            "x-sf-title": {
              "en": "Protocols",
              "zh": "协议"
            }
          },
          "raw": {
            "title": "Raw data",
            "x-sf-title": {
              "en": "Raw data",
              "zh": "原始数据"
            }
          },
          "upstreams": {
            "items": {
              "type": "string"
            },
            "title": "Upstream addresses",
            "type": "array",
            "x-sf-title": {
              "en": "Upstream addresses",
              "zh": "回源地址"
            }
          }
        },
        "required": [
          "id",
          "raw"
        ],
        "type": "object",
        "x-sf-order": [
          "id",
          "name",
          "domains",
          "enabled",
          "listen",
          "upstreams",
          "protocols",
          "raw"
        ]
      },
      "title": "Result items",
      "type": "array",
      "x-sf-title": {
        "en": "Result items",
        "zh": "结果条目"
      }
    }
  },
  "required": [
    "items"
  ],
  "type": "object",
  "x-sf-order": [
    "items"
  ]
}
```

