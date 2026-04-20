import { useEffect, useState } from 'react'
import { Card, Typography, Tag, Row, Col, Spin, Badge, Tooltip } from 'antd'
import {
  DatabaseOutlined,
  TableOutlined,
  EyeOutlined,
  KeyOutlined,
  ThunderboltOutlined,
  CopyOutlined,
} from '@ant-design/icons'
import api from '../../api/client'

const { Title, Text } = Typography

interface ColumnInfo {
  name: string
  type: string
  nullable: number
  is_pk: number
  position: number
}

interface TableInfo {
  name: string
  type: string
  columns: ColumnInfo[]
}

const typeColors: Record<string, string> = {
  NUMBER: '#00d4ff',
  VARCHAR: '#22c55e',
  VARCHAR2: '#22c55e',
  DATE: '#f59e0b',
  TIMESTAMP: '#f59e0b',
  CLOB: '#ec4899',
  BLOB: '#ef4444',
}

function getTypeColor(type: string): string {
  for (const [key, color] of Object.entries(typeColors)) {
    if (type.toUpperCase().includes(key)) return color
  }
  return '#94a3b8'
}

const apiEndpoints = [
  { method: 'GET', path: '/api/{table}', desc: 'List with filters', color: '#22c55e' },
  { method: 'GET', path: '/api/{table}/{id}', desc: 'Single record', color: '#22c55e' },
  { method: 'POST', path: '/api/{table}', desc: 'Create record', color: '#00d4ff' },
  { method: 'PATCH', path: '/api/{table}?filter', desc: 'Update records', color: '#f59e0b' },
  { method: 'DELETE', path: '/api/{table}?filter', desc: 'Delete records', color: '#ef4444' },
]

export default function SchemaExplorer() {
  const [tables, setTables] = useState<TableInfo[]>([])
  const [loading, setLoading] = useState(true)
  const [selected, setSelected] = useState<string | null>(null)
  const [copiedPath, setCopiedPath] = useState<string | null>(null)

  useEffect(() => {
    api.get('/admin/tables')
      .then(res => {
        setTables(res.data || [])
        if (res.data?.length > 0) setSelected(res.data[0].name)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  const selectedTable = tables.find(t => t.name === selected)
  const tablesList = tables.filter(t => t.type?.toLowerCase() === 'table')
  const viewsList = tables.filter(t => t.type?.toLowerCase() === 'view')

  const copyPath = (path: string) => {
    const full = path.replace('{table}', selected?.toLowerCase() || '')
    navigator.clipboard.writeText(full)
    setCopiedPath(path)
    setTimeout(() => setCopiedPath(null), 1500)
  }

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
          <DatabaseOutlined style={{ marginRight: 8, color: '#00d4ff' }} />
          Schema Explorer
        </Title>
        <Text style={{ color: '#64748b' }}>
          Auto-discovered {tablesList.length} tables, {viewsList.length} views from YashanDB
        </Text>
      </div>

      <Row gutter={16}>
        {/* Left: Table List */}
        <Col span={6}>
          <Card
            title={
              <span style={{ color: '#e2e8f0', fontSize: 13 }}>
                <DatabaseOutlined style={{ marginRight: 6 }} />
                Objects ({tables.length})
              </span>
            }
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b' }, body: { padding: '8px 0' } }}
          >
            {tablesList.length > 0 && (
              <div style={{ padding: '4px 12px 8px' }}>
                <Text style={{ color: '#475569', fontSize: 10, textTransform: 'uppercase', letterSpacing: 1 }}>
                  Tables ({tablesList.length})
                </Text>
              </div>
            )}
            {tablesList.map(t => (
              <div
                key={t.name}
                onClick={() => setSelected(t.name)}
                style={{
                  padding: '8px 16px',
                  cursor: 'pointer',
                  background: selected === t.name ? 'rgba(0, 212, 255, 0.08)' : 'transparent',
                  borderLeft: selected === t.name ? '2px solid #00d4ff' : '2px solid transparent',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                }}
              >
                <TableOutlined style={{ color: '#00d4ff', fontSize: 12 }} />
                <Text style={{ color: selected === t.name ? '#e2e8f0' : '#94a3b8', fontSize: 13 }}>
                  {t.name.toLowerCase()}
                </Text>
                <Badge count={t.columns?.length || 0} style={{ marginLeft: 'auto', background: '#1e293b', color: '#94a3b8', fontSize: 10 }} />
              </div>
            ))}

            {viewsList.length > 0 && (
              <>
                <div style={{ padding: '12px 12px 8px' }}>
                  <Text style={{ color: '#475569', fontSize: 10, textTransform: 'uppercase', letterSpacing: 1 }}>
                    Views ({viewsList.length})
                  </Text>
                </div>
                {viewsList.map(t => (
                  <div
                    key={t.name}
                    onClick={() => setSelected(t.name)}
                    style={{
                      padding: '8px 16px',
                      cursor: 'pointer',
                      background: selected === t.name ? 'rgba(124, 58, 237, 0.08)' : 'transparent',
                      borderLeft: selected === t.name ? '2px solid #7c3aed' : '2px solid transparent',
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                    }}
                  >
                    <EyeOutlined style={{ color: '#7c3aed', fontSize: 12 }} />
                    <Text style={{ color: selected === t.name ? '#e2e8f0' : '#94a3b8', fontSize: 13 }}>
                      {t.name.toLowerCase()}
                    </Text>
                    <Badge count={t.columns?.length || 0} style={{ marginLeft: 'auto', background: '#1e293b', color: '#94a3b8', fontSize: 10 }} />
                  </div>
                ))}
              </>
            )}
          </Card>
        </Col>

        {/* Right: Detail */}
        <Col span={18}>
          {selectedTable ? (
            <>
              {/* Table Header */}
              <Card
                style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, marginBottom: 16 }}
                styles={{ body: { padding: 16 } }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 12 }}>
                  {selectedTable.type?.toLowerCase() === 'view' ? (
                    <EyeOutlined style={{ fontSize: 20, color: '#7c3aed' }} />
                  ) : (
                    <TableOutlined style={{ fontSize: 20, color: '#00d4ff' }} />
                  )}
                  <Title level={4} style={{ margin: 0 }}>
                    {selectedTable.name.toLowerCase()}
                  </Title>
                  <Tag color={selectedTable.type?.toLowerCase() === 'view' ? 'purple' : 'cyan'}>
                    {selectedTable.type?.toUpperCase()}
                  </Tag>
                  <Tag style={{ background: '#1e293b', color: '#94a3b8', border: 'none' }}>
                    {selectedTable.columns?.length || 0} columns
                  </Tag>
                </div>

                {/* Columns */}
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 8 }}>
                  {selectedTable.columns?.map((col) => (
                    <div
                      key={col.name}
                      style={{
                        background: '#0f172a',
                        border: '1px solid #1e293b',
                        borderRadius: 8,
                        padding: '8px 12px',
                        display: 'flex',
                        alignItems: 'center',
                        gap: 8,
                      }}
                    >
                      {col.is_pk ? (
                        <Tooltip title="Primary Key">
                          <KeyOutlined style={{ color: '#f59e0b', fontSize: 14 }} />
                        </Tooltip>
                      ) : (
                        <div style={{ width: 14 }} />
                      )}
                      <Text style={{ color: '#e2e8f0', fontFamily: 'monospace', fontSize: 13, flex: 1 }}>
                        {col.name.toLowerCase()}
                      </Text>
                      <Tag
                        style={{
                          background: `${getTypeColor(col.type)}15`,
                          color: getTypeColor(col.type),
                          border: 'none',
                          fontSize: 11,
                          fontFamily: 'monospace',
                        }}
                      >
                        {col.type}
                      </Tag>
                      {col.nullable ? (
                        <Text style={{ color: '#475569', fontSize: 10 }}>NULL</Text>
                      ) : (
                        <Text style={{ color: '#ef4444', fontSize: 10, fontWeight: 600 }}>NOT NULL</Text>
                      )}
                    </div>
                  ))}
                </div>
              </Card>

              {/* Auto-generated API Endpoints */}
              {selectedTable.type?.toLowerCase() === 'table' && (
                <Card
                  title={
                    <span style={{ color: '#e2e8f0', fontSize: 13 }}>
                      <ThunderboltOutlined style={{ marginRight: 6, color: '#22c55e' }} />
                      Auto-generated REST Endpoints
                    </span>
                  }
                  style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
                  styles={{ header: { borderBottom: '1px solid #1e293b' }, body: { padding: 12 } }}
                >
                  {apiEndpoints.map((ep) => (
                    <div
                      key={ep.method + ep.path}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 12,
                        padding: '8px 12px',
                        borderRadius: 6,
                        marginBottom: 4,
                        background: '#0f172a',
                        border: '1px solid #1e293b',
                      }}
                    >
                      <Tag
                        style={{
                          background: `${ep.color}15`,
                          color: ep.color,
                          border: 'none',
                          fontWeight: 700,
                          fontFamily: 'monospace',
                          fontSize: 11,
                          width: 56,
                          textAlign: 'center',
                        }}
                      >
                        {ep.method}
                      </Tag>
                      <Text
                        style={{
                          color: '#e2e8f0',
                          fontFamily: 'monospace',
                          fontSize: 13,
                          flex: 1,
                        }}
                      >
                        /api/{selectedTable.name.toLowerCase()}
                        {ep.path.includes('{id}') && '/{id}'}
                        {ep.path.includes('filter') && '?id=eq.N'}
                      </Text>
                      <Text style={{ color: '#64748b', fontSize: 12 }}>{ep.desc}</Text>
                      <Tooltip title={copiedPath === ep.path ? 'Copied!' : 'Copy'}>
                        <CopyOutlined
                          style={{ color: '#475569', cursor: 'pointer' }}
                          onClick={() => copyPath(ep.path.replace('{table}', selectedTable.name.toLowerCase()))}
                        />
                      </Tooltip>
                    </div>
                  ))}
                </Card>
              )}
            </>
          ) : (
            <Card
              style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, textAlign: 'center', padding: 60 }}
            >
              <DatabaseOutlined style={{ fontSize: 48, color: '#334155' }} />
              <div style={{ color: '#64748b', marginTop: 16 }}>Select a table or view to explore</div>
            </Card>
          )}
        </Col>
      </Row>
    </div>
  )
}
