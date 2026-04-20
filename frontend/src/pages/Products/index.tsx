import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Select, Space, Popconfirm, Tag, Typography, message } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { crud } from '../../api/client'
import type { Product } from '../../api/types'

const { Title } = Typography

export default function Products() {
  const [products, setProducts] = useState<Product[]>([])
  const [loading, setLoading] = useState(false)
  const [modalOpen, setModalOpen] = useState(false)
  const [editProduct, setEditProduct] = useState<Product | null>(null)
  const [form] = Form.useForm()

  const fetchProducts = () => {
    setLoading(true)
    crud.list<Product>('products', { order: 'id.asc', limit: '50' })
      .then(res => setProducts(res.data))
      .finally(() => setLoading(false))
  }

  useEffect(() => { fetchProducts() }, [])

  const handleSave = async () => {
    try {
      const values = await form.validateFields()
      if (editProduct) {
        await crud.update('products', editProduct.ID, values)
        message.success('Product updated')
      } else {
        await crud.create('products', values)
        message.success('Product created')
      }
      setModalOpen(false)
      setEditProduct(null)
      form.resetFields()
      fetchProducts()
    } catch { /* validation error */ }
  }

  const handleDelete = async (id: number) => {
    await crud.delete('products', id)
    message.success('Product deleted')
    fetchProducts()
  }

  const openEdit = (p: Product) => {
    setEditProduct(p)
    form.setFieldsValue({
      name: p.NAME, category_id: Number(p.CATEGORY_ID), brand_id: Number(p.BRAND_ID),
      price: Number(p.PRICE), weight_kg: Number(p.WEIGHT_KG || 0), stock: Number(p.STOCK || 0),
    })
    setModalOpen(true)
  }

  const openCreate = () => {
    setEditProduct(null)
    form.resetFields()
    setModalOpen(true)
  }

  const columns = [
    { title: 'ID', dataIndex: 'ID', key: 'id', render: (v: any) => Number(v) },
    { title: 'Name', dataIndex: 'NAME', key: 'name' },
    { title: 'Category', dataIndex: 'CATEGORY_ID', key: 'cat', render: (v: any) => {
      const map: Record<string, string> = { '1': '猫粮', '2': '狗粮', '3': '小宠' }
      return <Tag color="blue">{map[v] || v}</Tag>
    }},
    { title: 'Price', dataIndex: 'PRICE', key: 'price', render: (v: any) => `¥${Number(v).toFixed(2)}` },
    { title: 'Weight', dataIndex: 'WEIGHT_KG', key: 'weight', render: (v: any) => v ? `${Number(v)}kg` : '-' },
    { title: 'Stock', dataIndex: 'STOCK', key: 'stock', render: (v: any) => {
      const n = Number(v)
      return <span style={{ color: n < 50 ? '#ef4444' : n < 100 ? '#f59e0b' : '#22c55e' }}>{n}</span>
    }},
    {
      title: 'Actions', key: 'actions',
      render: (_: any, record: Product) => (
        <Space>
          <Button size="small" onClick={() => openEdit(record)}>Edit</Button>
          <Popconfirm title="Delete this product?" onConfirm={() => handleDelete(Number(record.ID))}>
            <Button size="small" danger>Delete</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <Title level={3} style={{ margin: 0, color: '#e2e8f0' }}>Products</Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>Add Product</Button>
      </div>
      <Table
        dataSource={products}
        columns={columns}
        rowKey={(r) => String(r.ID)}
        loading={loading}
        size="small"
      />
      <Modal
        title={editProduct ? 'Edit Product' : 'Add Product'}
        open={modalOpen}
        onOk={handleSave}
        onCancel={() => { setModalOpen(false); setEditProduct(null) }}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="Name" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="category_id" label="Category" rules={[{ required: true }]}>
            <Select options={[
              { value: 1, label: '猫粮' },
              { value: 2, label: '狗粮' },
              { value: 3, label: '小宠' },
            ]} />
          </Form.Item>
          <Form.Item name="brand_id" label="Brand">
            <Select options={[
              { value: 1, label: '皇家 (Royal Canin)' },
              { value: 2, label: '冠能 (Pro Plan)' },
              { value: 3, label: '比瑞吉' },
              { value: 4, label: '渴望 (Orijen)' },
            ]} />
          </Form.Item>
          <Form.Item name="price" label="Price (¥)" rules={[{ required: true }]}>
            <InputNumber min={0} step={0.01} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="weight_kg" label="Weight (kg)">
            <InputNumber min={0} step={0.01} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="stock" label="Stock" initialValue={0}>
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
