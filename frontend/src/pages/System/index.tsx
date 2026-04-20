import { useEffect, useState } from 'react'
import { Card, Row, Col, Typography, Table, Tag, Spin, Collapse, Badge } from 'antd'
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  ApiOutlined,
  DatabaseOutlined,
  CodeOutlined,
  SafetyCertificateOutlined,
  ThunderboltOutlined,
  EyeOutlined,
  BranchesOutlined,
  CloudServerOutlined,
  ControlOutlined,
} from '@ant-design/icons'
import api from '../../api/client'

const { Title, Text, Paragraph } = Typography

interface HealthData {
  status: string
  db: string
  version: string
  error?: string
}

interface AuditEntry {
  id: number
  action_time: string
  action: string
  table_name: string
  record_key: string
  new_data: string
  ip_address: string
}

const actionColors: Record<string, string> = {
  POST: 'green',
  PATCH: 'blue',
  DELETE: 'red',
}

// Architecture layers
const archLayers = [
  {
    id: 'client',
    label: 'Client Layer',
    icon: <ApiOutlined />,
    items: ['Browser SPA', 'curl / HTTPie', 'SDK / Integration'],
    color: '#00d4ff',
    code: `// Frontend API call (zero config)
const res = await fetch('/api/customers?limit=10')
const data = await res.json()
// → Auto-generated from YashanDB schema`,
  },
  {
    id: 'middleware',
    label: 'Gin Middleware Chain',
    icon: <SafetyCertificateOutlined />,
    items: ['Audit Logger (async)', 'JWT Authentication', 'Tenant Routing', 'Traceability'],
    color: '#7c3aed',
    code: `// Middleware registration (cmd/yashanrest/main.go)
r.Use(gin.Logger(), gin.Recovery())
r.Use(middleware.AuditMiddleware(db))  // Async write logging
// JWT + Tenant middlewares ready to activate`,
  },
  {
    id: 'router',
    label: 'Dynamic Schema-Driven Router',
    icon: <BranchesOutlined />,
    items: ['/api/{table} → Collection CRUD', '/api/rpc/{sp} → PL/SQL RPC', '/api/admin → Management'],
    color: '#22c55e',
    code: `// Dynamic route registration (internal/api/)
tables := registry.Tables()
for _, t := range tables {
    // Auto-generates GET/POST/PATCH/DELETE
    registerCollectionRoutes(r, db, registry)
}
registerRPCRoutes(r, db)      // Stored procedures
registerAdminRoutes(r, db)    // Schema browser + audit`,
  },
  {
    id: 'builder',
    label: 'Query / Write Builder',
    icon: <CodeOutlined />,
    items: ['PostgREST filter syntax', 'Column selection (select=)', 'Pagination (offset/limit)', 'Sorting (order=)'],
    color: '#f59e0b',
    code: `// PostgREST-compatible query builder
qb := query.NewQueryBuilder("orders").
    Select("id,customer_id,total_amount").
    Where("status", "eq", "completed").
    OrderBy("total_amount.desc").
    Limit(10).Offset(0)
// → SELECT ID, CUSTOMER_ID, TOTAL_AMOUNT
//   FROM ORDERS WHERE STATUS = 'COMPLETED'
//   ORDER BY TOTAL_AMOUNT DESC FETCH FIRST 10 ROWS ONLY`,
  },
  {
    id: 'pool',
    label: 'database/sql Connection Pool',
    icon: <CloudServerOutlined />,
    items: ['MaxOpen=50', 'MaxIdle=10', 'Context timeouts', 'Health monitoring'],
    color: '#ec4899',
    code: `// Standard Go connection pool
db := yashan.Open(dsn)
db.SetMaxOpenConns(50)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(30 * time.Minute)
// Uses database/sql interface for compatibility`,
  },
  {
    id: 'driver',
    label: 'YashanDB Native Driver',
    icon: <DatabaseOutlined />,
    items: ['Pure Go syscall (no CGo)', 'yascli.dll / libyascli.so', 'Cross-platform', 'Full CRUD support'],
    color: '#ef4444',
    code: `// Pure syscall driver (internal/adapter/yashan/)
yacConnect:   // Establish connection
yacPrepare:   // Prepare statement
yacExecute:   // Execute with params
yacBindCol:   // Bind result columns
yacFetch:     // Iterate result rows
// Zero CGo → cross-compile friendly`,
  },
]

// Tech highlight cards
const techHighlights = [
  {
    title: 'Pure Go Driver',
    desc: 'No CGo, no ODBC. Direct syscall to yascli.dll/so. Cross-compile Windows/Linux.',
    icon: <DatabaseOutlined />,
    color: '#00d4ff',
  },
  {
    title: 'Schema Introspection',
    desc: 'Auto-discovers USER_TABLES, USER_TAB_COLUMNS, USER_CONSTRAINTS. Zero-config REST API.',
    icon: <EyeOutlined />,
    color: '#7c3aed',
  },
  {
    title: 'Zero-Code REST',
    desc: 'Connect to YashanDB → instant REST API. Schema changes auto-reflected.',
    icon: <ThunderboltOutlined />,
    color: '#22c55e',
  },
  {
    title: 'PostgREST Compatible',
    desc: 'eq/neq/gt/lt/like/in/is filters + pagination + sorting + column selection.',
    icon: <CodeOutlined />,
    color: '#f59e0b',
  },
  {
    title: 'PL/SQL RPC',
    desc: 'Stored procedures exposed as POST /api/rpc/:name. Supports ordered args.',
    icon: <BranchesOutlined />,
    color: '#ec4899',
  },
  {
    title: 'Async Audit',
    desc: 'Write operations logged asynchronously. Non-blocking, zero latency impact.',
    icon: <SafetyCertificateOutlined />,
    color: '#ef4444',
  },
  {
    title: '50+ Concurrent',
    desc: 'database/sql standard pool. MaxOpen=50, tested with concurrent workloads.',
    icon: <CloudServerOutlined />,
    color: '#14b8a6',
  },
]

export default function System() {
  const [health, setHealth] = useState<HealthData | null>(null)
  const [audit, setAudit] = useState<AuditEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [expandedLayer, setExpandedLayer] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([
      api.get('/../health').catch(() => ({ data: null })),
      api.get('/admin/audit?limit=30').catch(() => ({ data: [] })),
    ]).then(([healthRes, auditRes]) => {
      setHealth(healthRes.data)
      setAudit(Array.isArray(auditRes.data) ? auditRes.data : [])
      setLoading(false)
    })
  }, [])

  const auditColumns = [
    {
      title: 'Time',
      dataIndex: 'action_time',
      key: 'time',
      width: 180,
      render: (v: string) => (
        <Text style={{ color: '#94a3b8', fontSize: 12, fontFamily: 'monospace' }}>
          {v ? new Date(v).toLocaleString() : '-'}
        </Text>
      ),
    },
    {
      title: 'Action',
      dataIndex: 'action',
      key: 'action',
      width: 80,
      render: (v: string) => <Tag color={actionColors[v] || 'default'}>{v}</Tag>,
    },
    {
      title: 'Table',
      dataIndex: 'table_name',
      key: 'table',
      width: 120,
      render: (v: string) => <Text style={{ color: '#e2e8f0', fontFamily: 'monospace' }}>{v}</Text>,
    },
    {
      title: 'IP',
      dataIndex: 'ip_address',
      key: 'ip',
      width: 140,
      render: (v: string) => <Text style={{ color: '#64748b', fontSize: 12 }}>{v || '-'}</Text>,
    },
    {
      title: 'Data',
      dataIndex: 'new_data',
      key: 'data',
      ellipsis: true,
      render: (v: string) => (
        <Text style={{ color: '#94a3b8', fontSize: 12, fontFamily: 'monospace' }}>
          {v ? (v.length > 80 ? v.slice(0, 80) + '...' : v) : '-'}
        </Text>
      ),
    },
  ]

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', padding: 100 }}>
        <Spin size="large" />
      </div>
    )
  }

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <Title level={3} style={{ marginBottom: 4 }}>
          <ControlOutlined style={{ marginRight: 8, color: '#00d4ff' }} />
          System & Architecture
        </Title>
        <Text style={{ color: '#64748b' }}>Technical architecture overview and runtime monitoring</Text>
      </div>

      {/* Health Status Bar */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col span={8}>
          <Card
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ body: { padding: 20 } }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <Badge
                status={health?.status === 'ok' ? 'success' : 'error'}
                style={{ fontSize: 16 }}
              />
              <div>
                <div style={{ color: '#64748b', fontSize: 11, textTransform: 'uppercase', letterSpacing: 1 }}>Server Status</div>
                <div style={{ color: health?.status === 'ok' ? '#22c55e' : '#ef4444', fontSize: 18, fontWeight: 700 }}>
                  {health?.status === 'ok' ? 'Running' : 'Degraded'}
                </div>
              </div>
            </div>
          </Card>
        </Col>
        <Col span={8}>
          <Card
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ body: { padding: 20 } }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <DatabaseOutlined style={{ fontSize: 20, color: health?.db === 'connected' ? '#00d4ff' : '#ef4444' }} />
              <div>
                <div style={{ color: '#64748b', fontSize: 11, textTransform: 'uppercase', letterSpacing: 1 }}>YashanDB</div>
                <div style={{ color: '#e2e8f0', fontSize: 16, fontWeight: 600 }}>
                  {health?.db === 'connected' ? health.version : 'Disconnected'}
                </div>
              </div>
            </div>
          </Card>
        </Col>
        <Col span={8}>
          <Card
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ body: { padding: 20 } }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <CloudServerOutlined style={{ fontSize: 20, color: '#7c3aed' }} />
              <div>
                <div style={{ color: '#64748b', fontSize: 11, textTransform: 'uppercase', letterSpacing: 1 }}>Connection Pool</div>
                <div style={{ color: '#e2e8f0', fontSize: 16, fontWeight: 600 }}>
                  MaxOpen 50 / MaxIdle 10
                </div>
              </div>
            </div>
          </Card>
        </Col>
      </Row>

      {/* Architecture Diagram */}
      <Card
        title={
          <span style={{ color: '#e2e8f0', fontSize: 14 }}>
            <BranchesOutlined style={{ marginRight: 8, color: '#7c3aed' }} />
            Architecture Layers
            <Tag color="purple" style={{ marginLeft: 8 }}>Click to expand code</Tag>
          </span>
        }
        style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, marginBottom: 24 }}
        styles={{ header: { borderBottom: '1px solid #1e293b' } }}
      >
        <div style={{ padding: '0 8px' }}>
          {archLayers.map((layer, idx) => (
            <div key={layer.id}>
              <div
                className="arch-layer"
                style={{
                  borderLeft: `3px solid #1e293b`,
                  cursor: 'pointer',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 16,
                }}
                onClick={() => setExpandedLayer(expandedLayer === layer.id ? null : layer.id)}
              >
                <div style={{ color: '#94a3b8', fontSize: 20 }}>{layer.icon}</div>
                <div style={{ flex: 1 }}>
                  <div style={{ color: '#e2e8f0', fontWeight: 600, fontSize: 14 }}>{layer.label}</div>
                  <div style={{ display: 'flex', gap: 8, marginTop: 4 }}>
                    {layer.items.map((item) => (
                      <Tag key={item} style={{ background: '#1e293b', color: '#94a3b8', border: 'none', fontSize: 11 }}>
                        {item}
                      </Tag>
                    ))}
                  </div>
                </div>
                <div style={{ color: '#475569', fontSize: 10 }}>
                  {expandedLayer === layer.id ? '▲' : '▼'}
                </div>
              </div>
              {expandedLayer === layer.id && (
                <div
                  className="code-block"
                  style={{ margin: '8px 0 12px 28px', borderLeft: '3px solid #1e293b' }}
                >
                  <pre style={{ margin: 0, whiteSpace: 'pre-wrap', fontSize: 12 }}>{layer.code}</pre>
                </div>
              )}
              {idx < archLayers.length - 1 && (
                <div style={{ textAlign: 'center', color: '#334155', padding: '2px 0', fontSize: 10 }}>│</div>
              )}
            </div>
          ))}
        </div>
      </Card>

      {/* Tech Highlights */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        {techHighlights.map((tech) => (
          <Col span={12} key={tech.title}>
            <Card
              style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
              styles={{ body: { padding: 16 } }}
              hoverable
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
                <div
                  style={{
                    width: 40,
                    height: 40,
                    borderRadius: 10,
                    background: '#1e293b',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: '#94a3b8',
                    fontSize: 18,
                    flexShrink: 0,
                  }}
                >
                  {tech.icon}
                </div>
                <div>
                  <div style={{ color: '#e2e8f0', fontWeight: 600, fontSize: 13, marginBottom: 4 }}>{tech.title}</div>
                  <div style={{ color: '#94a3b8', fontSize: 12, lineHeight: 1.5 }}>{tech.desc}</div>
                </div>
              </div>
            </Card>
          </Col>
        ))}
      </Row>

      {/* Audit Log */}
      <Card
        title={
          <span style={{ color: '#e2e8f0', fontSize: 14 }}>
            <SafetyCertificateOutlined style={{ marginRight: 8, color: '#22c55e' }} />
            Audit Log
            <Tag color="green" style={{ marginLeft: 8 }}>Live</Tag>
          </span>
        }
        style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
        styles={{ header: { borderBottom: '1px solid #1e293b' } }}
      >
        <Table
          dataSource={audit}
          columns={auditColumns}
          rowKey="id"
          size="small"
          pagination={{ pageSize: 8, size: 'small' }}
          style={{ background: 'transparent' }}
        />
      </Card>
    </div>
  )
}
