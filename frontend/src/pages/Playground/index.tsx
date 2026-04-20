import { useEffect, useState, useCallback } from 'react'
import { Card, Select, Typography, Tag, Button, Row, Col, Input, Space, Tooltip, message } from 'antd'
import {
  ThunderboltOutlined,
  SendOutlined,
  CopyOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  DeleteOutlined,
  EditOutlined,
  SearchOutlined,
  PlusOutlined,
} from '@ant-design/icons'
import api from '../../api/client'

const { Title, Text } = Typography
const { TextArea } = Input

interface TableInfo {
  name: string
  type: string
}

type HttpMethod = 'GET' | 'POST' | 'PATCH' | 'DELETE'

const methodConfig: Record<HttpMethod, { color: string; icon: React.ReactNode }> = {
  GET: { color: '#22c55e', icon: <SearchOutlined /> },
  POST: { color: '#00d4ff', icon: <PlusOutlined /> },
  PATCH: { color: '#f59e0b', icon: <EditOutlined /> },
  DELETE: { color: '#ef4444', icon: <DeleteOutlined /> },
}

const filterOps = ['eq', 'neq', 'gt', 'gte', 'lt', 'lte', 'like', 'ilike', 'in', 'is']

export default function Playground() {
  const [tables, setTables] = useState<TableInfo[]>([])
  const [selectedTable, setSelectedTable] = useState<string>('')
  const [method, setMethod] = useState<HttpMethod>('GET')
  const [columns, setColumns] = useState<string>('')
  const [filters, setFilters] = useState<Array<{ column: string; op: string; value: string }>>([
    { column: '', op: 'eq', value: '' },
  ])
  const [orderBy, setOrderBy] = useState<string>('')
  const [limit, setLimit] = useState<string>('20')
  const [body, setBody] = useState<string>('')
  const [response, setResponse] = useState<string>('')
  const [status, setStatus] = useState<number | null>(null)
  const [duration, setDuration] = useState<number | null>(null)
  const [curlCmd, setCurlCmd] = useState<string>('')
  const [copied, setCopied] = useState(false)
  const [loading, setLoading] = useState(false)

  // RPC state
  const [mode, setMode] = useState<'table' | 'rpc'>('table')
  const [spName, setSpName] = useState<string>('')
  const [spArgs, setSpArgs] = useState<string>('')

  useEffect(() => {
    api.get('/admin/tables').then(res => {
      const data = res.data || []
      setTables(data)
      if (data.length > 0) setSelectedTable(data[0].name.toLowerCase())
    }).catch(() => {})
  }, [])

  const buildUrl = useCallback(() => {
    if (mode === 'rpc') {
      return `/rpc/${spName}`
    }

    let url = `/${selectedTable}`
    const params: string[] = []

    if (columns) params.push(`select=${columns}`)

    filters.forEach(f => {
      if (f.column && f.value) {
        params.push(`${f.column}=${f.op}.${f.value}`)
      }
    })

    if (orderBy) params.push(`order=${orderBy}`)
    if (limit) params.push(`limit=${limit}`)

    if (params.length > 0) url += '?' + params.join('&')
    return url
  }, [mode, selectedTable, columns, filters, orderBy, limit, spName])

  const buildCurl = useCallback(() => {
    const url = `http://localhost:8081/api${buildUrl()}`
    if (mode === 'rpc') {
      const argsBody = spArgs.trim()
      return `curl -X POST ${url} \\\n  -H "Content-Type: application/json" \\\n  -d '{"args":[${argsBody}]}'`
    }
    if (method === 'GET') {
      return `curl ${url}`
    }
    const data = body || '{}'
    return `curl -X ${method} ${url} \\\n  -H "Content-Type: application/json" \\\n  -d '${data}'`
  }, [buildUrl, mode, method, body, spArgs])

  const executeQuery = async () => {
    setLoading(true)
    setResponse('')
    setStatus(null)
    setDuration(null)

    const start = performance.now()
    setCurlCmd(buildCurl())

    try {
      let res
      if (mode === 'rpc') {
        const args = spArgs.split(',').map(a => {
          const trimmed = a.trim()
          if (!trimmed) return null
          return isNaN(Number(trimmed)) ? `"${trimmed}"` : Number(trimmed)
        }).filter(a => a !== null)
        res = await api.post(`/rpc/${spName}`, { args })
      } else if (method === 'GET') {
        res = await api.get(buildUrl())
      } else if (method === 'POST') {
        res = await api.post(buildUrl(), JSON.parse(body || '{}'))
      } else if (method === 'PATCH') {
        res = await api.patch(buildUrl(), JSON.parse(body || '{}'))
      } else if (method === 'DELETE') {
        res = await api.delete(buildUrl())
      }

      const elapsed = Math.round(performance.now() - start)
      setDuration(elapsed)
      setStatus(res!.status)
      setResponse(JSON.stringify(res!.data, null, 2))
    } catch (err: any) {
      const elapsed = Math.round(performance.now() - start)
      setDuration(elapsed)
      if (err.response) {
        setStatus(err.response.status)
        setResponse(JSON.stringify(err.response.data, null, 2))
      } else {
        setStatus(0)
        setResponse(err.message || 'Request failed')
      }
    } finally {
      setLoading(false)
    }
  }

  const copyCurl = () => {
    navigator.clipboard.writeText(curlCmd)
    setCopied(true)
    message.success('cURL copied!')
    setTimeout(() => setCopied(false), 2000)
  }

  const statusColor = status
    ? (status < 300 ? '#22c55e' : status < 500 ? '#f59e0b' : '#ef4444')
    : '#94a3b8'

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <Title level={3} style={{ marginBottom: 4 }}>
          <ThunderboltOutlined style={{ marginRight: 8, color: '#f59e0b' }} />
          API Playground
        </Title>
        <Text style={{ color: '#64748b' }}>
          Interactive REST API explorer — auto-generated from YashanDB schema
        </Text>
      </div>

      {/* Mode Switcher */}
      <div style={{ marginBottom: 16, display: 'flex', gap: 8 }}>
        <Button
          type={mode === 'table' ? 'primary' : 'default'}
          onClick={() => setMode('table')}
          icon={<SearchOutlined />}
          size="small"
        >
          Table / View
        </Button>
        <Button
          type={mode === 'rpc' ? 'primary' : 'default'}
          onClick={() => setMode('rpc')}
          icon={<ThunderboltOutlined />}
          size="small"
        >
          RPC (Stored Procedure)
        </Button>
      </div>

      <Row gutter={16}>
        {/* Left Panel: Request Builder */}
        <Col span={12}>
          <Card
            title={<span style={{ color: '#e2e8f0', fontSize: 13 }}>Request Builder</span>}
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b' } }}
          >
            {mode === 'table' ? (
              <>
                {/* Method + Table */}
                <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
                  <Select
                    value={method}
                    onChange={setMethod}
                    style={{ width: 120 }}
                    options={Object.entries(methodConfig).map(([m, cfg]) => ({
                      value: m,
                      label: (
                        <span style={{ color: cfg.color, fontWeight: 700, fontFamily: 'monospace' }}>
                          {cfg.icon} {m}
                        </span>
                      ),
                    }))}
                  />
                  <Select
                    value={selectedTable}
                    onChange={setSelectedTable}
                    style={{ flex: 1 }}
                    showSearch
                    options={tables.map(t => ({
                      value: t.name.toLowerCase(),
                      label: (
                        <span>
                          <Text style={{ fontFamily: 'monospace' }}>{t.name.toLowerCase()}</Text>
                          <Tag
                            color={t.type?.toLowerCase() === 'view' ? 'purple' : 'cyan'}
                            style={{ marginLeft: 8, fontSize: 10 }}
                          >
                            {t.type?.toUpperCase()}
                          </Tag>
                        </span>
                      ),
                    }))}
                  />
                </div>

                {/* GET: Select columns */}
                {method === 'GET' && (
                  <>
                    <div style={{ marginBottom: 12 }}>
                      <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                        Columns (select)
                      </Text>
                      <Input
                        placeholder="id,name,status (comma-separated, empty = all)"
                        value={columns}
                        onChange={e => setColumns(e.target.value)}
                        style={{ fontFamily: 'monospace' }}
                      />
                    </div>

                    {/* Filters */}
                    <div style={{ marginBottom: 12 }}>
                      <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                        Filters
                      </Text>
                      {filters.map((f, idx) => (
                        <div key={idx} style={{ display: 'flex', gap: 4, marginBottom: 4 }}>
                          <Input
                            placeholder="column"
                            value={f.column}
                            onChange={e => {
                              const next = [...filters]
                              next[idx].column = e.target.value
                              setFilters(next)
                            }}
                            style={{ flex: 1, fontFamily: 'monospace' }}
                            size="small"
                          />
                          <Select
                            value={f.op}
                            onChange={v => {
                              const next = [...filters]
                              next[idx].op = v
                              setFilters(next)
                            }}
                            style={{ width: 80 }}
                            options={filterOps.map(op => ({ value: op, label: op }))}
                            size="small"
                          />
                          <Input
                            placeholder="value"
                            value={f.value}
                            onChange={e => {
                              const next = [...filters]
                              next[idx].value = e.target.value
                              setFilters(next)
                            }}
                            style={{ flex: 1, fontFamily: 'monospace' }}
                            size="small"
                          />
                          {idx === filters.length - 1 && (
                            <Button
                              size="small"
                              onClick={() => setFilters([...filters, { column: '', op: 'eq', value: '' }])}
                            >
                              +
                            </Button>
                          )}
                        </div>
                      ))}
                    </div>

                    {/* Order + Limit */}
                    <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
                      <div style={{ flex: 1 }}>
                        <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                          Order
                        </Text>
                        <Input
                          placeholder="column.desc"
                          value={orderBy}
                          onChange={e => setOrderBy(e.target.value)}
                          style={{ fontFamily: 'monospace' }}
                          size="small"
                        />
                      </div>
                      <div style={{ width: 100 }}>
                        <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                          Limit
                        </Text>
                        <Input
                          placeholder="20"
                          value={limit}
                          onChange={e => setLimit(e.target.value)}
                          style={{ fontFamily: 'monospace' }}
                          size="small"
                        />
                      </div>
                    </div>
                  </>
                )}

                {/* POST/PATCH: Body */}
                {(method === 'POST' || method === 'PATCH') && (
                  <div style={{ marginBottom: 16 }}>
                    <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                      Request Body (JSON)
                    </Text>
                    <TextArea
                      rows={8}
                      value={body}
                      onChange={e => setBody(e.target.value)}
                      placeholder='{"name": "value", "price": 99.99}'
                      style={{ fontFamily: 'monospace', fontSize: 13, background: '#0f172a', color: '#e2e8f0' }}
                    />
                  </div>
                )}

                {/* DELETE: Note */}
                {method === 'DELETE' && (
                  <div style={{ marginBottom: 16, padding: 12, background: '#7f1d1d30', borderRadius: 8, border: '1px solid #7f1d1d50' }}>
                    <Text style={{ color: '#fca5a5', fontSize: 12 }}>
                      DELETE requires a filter. Add a filter column (e.g., id) and value above.
                    </Text>
                  </div>
                )}

                {/* PATCH: requires filter */}
                {method === 'PATCH' && (
                  <div style={{ marginBottom: 12 }}>
                    <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                      Filter (required)
                    </Text>
                    {filters.map((f, idx) => (
                      <div key={idx} style={{ display: 'flex', gap: 4, marginBottom: 4 }}>
                        <Input
                          placeholder="column (e.g. id)"
                          value={f.column}
                          onChange={e => {
                            const next = [...filters]
                            next[idx].column = e.target.value
                            setFilters(next)
                          }}
                          style={{ flex: 1, fontFamily: 'monospace' }}
                          size="small"
                        />
                        <Select
                          value={f.op}
                          onChange={v => {
                            const next = [...filters]
                            next[idx].op = v
                            setFilters(next)
                          }}
                          style={{ width: 80 }}
                          options={filterOps.map(op => ({ value: op, label: op }))}
                          size="small"
                        />
                        <Input
                          placeholder="value"
                          value={f.value}
                          onChange={e => {
                            const next = [...filters]
                            next[idx].value = e.target.value
                            setFilters(next)
                          }}
                          style={{ flex: 1, fontFamily: 'monospace' }}
                          size="small"
                        />
                      </div>
                    ))}
                  </div>
                )}
              </>
            ) : (
              /* RPC Mode */
              <>
                <div style={{ marginBottom: 16 }}>
                  <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                    Stored Procedure
                  </Text>
                  <Input
                    placeholder="sp_name (e.g. sp_product_stats)"
                    value={spName}
                    onChange={e => setSpName(e.target.value)}
                    style={{ fontFamily: 'monospace' }}
                  />
                </div>
                <div style={{ marginBottom: 16 }}>
                  <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                    Arguments (comma-separated, ordered)
                  </Text>
                  <Input
                    placeholder="1, 'string', 100  →  args array"
                    value={spArgs}
                    onChange={e => setSpArgs(e.target.value)}
                    style={{ fontFamily: 'monospace' }}
                  />
                </div>
                <div className="code-block" style={{ fontSize: 11, marginBottom: 16 }}>
                  <div style={{ color: '#64748b', marginBottom: 4 }}>Generated body:</div>
                  <pre style={{ margin: 0 }}>
                    {JSON.stringify({
                      args: spArgs.split(',').map(a => {
                        const t = a.trim()
                        if (!t) return null
                        return isNaN(Number(t)) ? t : Number(t)
                      }).filter(a => a !== null)
                    }, null, 2)}
                  </pre>
                </div>
              </>
            )}

            {/* URL Preview */}
            <div style={{ marginBottom: 12 }}>
              <Text style={{ color: '#94a3b8', fontSize: 11, display: 'block', marginBottom: 4 }}>
                Request URL
              </Text>
              <div className="code-block" style={{ padding: '8px 12px' }}>
                <Text style={{ color: '#22c55e', fontFamily: 'monospace', fontSize: 13 }}>
                  {mode === 'table' ? method : 'POST'}
                </Text>
                <Text style={{ color: '#e2e8f0', fontFamily: 'monospace', fontSize: 13 }}>
                  {' /api' + buildUrl()}
                </Text>
              </div>
            </div>

            <Button
              type="primary"
              icon={<SendOutlined />}
              onClick={executeQuery}
              loading={loading}
              block
              size="large"
              style={{
                background: mode === 'rpc' ? '#7c3aed' : methodConfig[method].color,
                fontWeight: 600,
              }}
            >
              {loading ? 'Executing...' : 'Send Request'}
            </Button>
          </Card>
        </Col>

        {/* Right Panel: Response */}
        <Col span={12}>
          {/* Response Status */}
          <div style={{ display: 'flex', gap: 12, marginBottom: 12 }}>
            {status !== null && (
              <Tag
                style={{
                  background: `${statusColor}15`,
                  color: statusColor,
                  border: `1px solid ${statusColor}40`,
                  fontWeight: 700,
                  fontSize: 13,
                  padding: '4px 12px',
                }}
                icon={status < 300 ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
              >
                {status}
              </Tag>
            )}
            {duration !== null && (
              <Tag style={{ background: '#1e293b', color: '#94a3b8', border: 'none', fontSize: 12 }}>
                {duration}ms
              </Tag>
            )}
          </div>

          {/* cURL Command */}
          {curlCmd && (
            <Card
              title={
                <span style={{ color: '#94a3b8', fontSize: 12 }}>
                  cURL
                  <Tooltip title={copied ? 'Copied!' : 'Copy'}>
                    <Button
                      type="text"
                      size="small"
                      icon={copied ? <CheckCircleOutlined style={{ color: '#22c55e' }} /> : <CopyOutlined />}
                      onClick={copyCurl}
                      style={{ marginLeft: 8 }}
                    />
                  </Tooltip>
                </span>
              }
              style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, marginBottom: 12 }}
              styles={{ header: { borderBottom: '1px solid #1e293b', minHeight: 36 }, body: { padding: 12 } }}
            >
              <pre className="code-block" style={{ margin: 0, fontSize: 11 }}>
                {curlCmd}
              </pre>
            </Card>
          )}

          {/* Response Body */}
          <Card
            title={<span style={{ color: '#94a3b8', fontSize: 12 }}>Response</span>}
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b', minHeight: 36 }, body: { padding: 12 } }}
          >
            <pre
              className="code-block"
              style={{
                margin: 0,
                minHeight: 300,
                maxHeight: 500,
                overflow: 'auto',
                fontSize: 12,
                color: response ? '#e2e8f0' : '#475569',
              }}
            >
              {response || '// Click "Send Request" to see the response'}
            </pre>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
