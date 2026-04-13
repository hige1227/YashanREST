<template>
  <div v-loading="loading">
    <el-page-header @back="$router.back()" style="margin-bottom: 16px">
      <template #content>
        <span>{{ $t('orders.orderNo') }} {{ order?.order_no }}</span>
        <el-tag :type="statusType(order?.status)" style="margin-left: 12px">
          {{ $t(`status.${order?.status}`) }}
        </el-tag>
      </template>
    </el-page-header>

    <el-row :gutter="16" v-if="order">
      <!-- Order info -->
      <el-col :span="16">
        <el-card :header="$t('detail.orderInfo')">
          <el-descriptions :column="2" border>
            <el-descriptions-item :label="$t('detail.orderNo')">{{ order.order_no }}</el-descriptions-item>
            <el-descriptions-item :label="$t('detail.status')">
              <el-tag :type="statusType(order.status)">{{ $t(`status.${order.status}`) }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item :label="$t('detail.orderDate')">{{ order.order_date }}</el-descriptions-item>
            <el-descriptions-item :label="$t('detail.totalAmount')">
              <span style="font-size:18px;font-weight:700;color:#F56C6C">${{ Number(order.total_amount).toLocaleString() }}</span>
            </el-descriptions-item>
            <el-descriptions-item :label="$t('detail.shippingAddress')" :span="2">{{ order.shipping_address }}</el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- Line items -->
        <el-card :header="$t('detail.orderItems')" style="margin-top: 16px">
          <el-table :data="order.items || []" stripe>
            <el-table-column type="index" width="50" />
            <el-table-column prop="sku" :label="$t('detail.sku')" width="120" />
            <el-table-column prop="product" :label="$t('detail.product')" />
            <el-table-column prop="category" :label="$t('detail.category')" width="110" />
            <el-table-column prop="quantity" :label="$t('detail.qty')" width="80" align="center" />
            <el-table-column :label="$t('detail.unitPrice')" width="110" align="right">
              <template #default="{ row }">${{ Number(row.unit_price).toLocaleString() }}</template>
            </el-table-column>
            <el-table-column :label="$t('detail.subtotal')" width="130" align="right">
              <template #default="{ row }">
                <span style="font-weight:600">${{ Number(row.subtotal).toLocaleString() }}</span>
              </template>
            </el-table-column>
          </el-table>
          <div style="text-align:right;margin-top:12px;font-size:16px">
            {{ $t('detail.total') }} <strong style="color:#F56C6C">${{ Number(order.total_amount).toLocaleString() }}</strong>
            ({{ $t('detail.items', { count: order.item_count }) }})
          </div>
        </el-card>
      </el-col>

      <!-- Right side info -->
      <el-col :span="8">
        <el-card :header="$t('detail.customerInfo')">
          <el-descriptions :column="1" border>
            <el-descriptions-item :label="$t('detail.customer')">{{ order.customer_name }}</el-descriptions-item>
            <el-descriptions-item :label="$t('detail.country')">
              <el-tag size="small">{{ order.country }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item :label="$t('detail.channel')">{{ order.channel }}</el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- Extra fields (JSONB demo) -->
        <el-card :header="$t('detail.extraInfo')" style="margin-top: 16px" v-if="order.extra">
          <el-descriptions :column="1" border>
            <el-descriptions-item
              v-for="(val, key) in order.extra"
              :key="key"
              :label="extraLabel(key)"
            >
              {{ val }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- Timeline -->
        <el-card :header="$t('detail.timeline')" style="margin-top: 16px">
          <el-timeline>
            <el-timeline-item :timestamp="$t('detail.orderCreated')" placement="top">
              {{ formatTime(order.created_at) }}
            </el-timeline-item>
            <el-timeline-item
              v-if="order.extra?.tracking"
              :timestamp="$t('detail.shipped')"
              placement="top"
              type="primary"
            >
              {{ $t('detail.trackingPrefix') }} {{ order.extra.tracking }}
            </el-timeline-item>
            <el-timeline-item :timestamp="$t('detail.lastUpdated')" placement="top">
              {{ formatTime(order.updated_at) }}
            </el-timeline-item>
          </el-timeline>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getOrderDetail } from '../api/postgrest'
import dayjs from 'dayjs'

const route = useRoute()
const { t } = useI18n()
const order = ref(null)
const loading = ref(true)

const extraLabelKeys = {
  tracking: 'detail.tracking',
  note: 'detail.note',
  promotion: 'detail.promotion',
  cancel_reason: 'detail.cancelReason',
}

function statusType(s) {
  return { pending: 'info', confirmed: 'warning', shipped: '', delivered: 'success', cancelled: 'danger' }[s] || 'info'
}

function extraLabel(key) {
  return extraLabelKeys[key] ? t(extraLabelKeys[key]) : key
}

function formatTime(t) {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'
}

onMounted(async () => {
  try {
    const res = await getOrderDetail(route.params.id)
    order.value = res.data[0] || null
  } finally {
    loading.value = false
  }
})
</script>
