<template>
  <div>
    <!-- Filters -->
    <el-card class="filter-card">
      <el-form :inline="true" :model="filters" @submit.prevent="search">
        <el-form-item :label="$t('orders.orderNo')">
          <el-input v-model="filters.keyword" :placeholder="$t('orders.searchPlaceholder')" clearable style="width:180px" />
        </el-form-item>
        <el-form-item :label="$t('orders.status')">
          <el-select v-model="filters.status" clearable :placeholder="$t('orders.all')" style="width:120px">
            <el-option v-for="key in STATUS_KEYS" :key="key" :label="$t(`status.${key}`)" :value="key" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('orders.country')">
          <el-select v-model="filters.country" clearable :placeholder="$t('orders.all')" style="width:140px">
            <el-option v-for="c in COUNTRY_VALUES" :key="c" :label="$t(`country.${c}`)" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('orders.dateRange')">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            :range-separator="$t('orders.rangeSeparator')"
            :start-placeholder="$t('orders.startDate')"
            :end-placeholder="$t('orders.endDate')"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            style="width:260px"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search">
            <el-icon><Search /></el-icon> {{ $t('orders.search') }}
          </el-button>
          <el-button @click="resetFilters">{{ $t('orders.reset') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Table -->
    <el-card style="margin-top: 16px">
      <el-table :data="orders" v-loading="loading" stripe style="width:100%">
        <el-table-column prop="order_no" :label="$t('orders.orderNo')" width="170">
          <template #default="{ row }">
            <el-link type="primary" @click="$router.push(`/orders/${row.id}`)">
              {{ row.order_no }}
            </el-link>
          </template>
        </el-table-column>
        <el-table-column :label="$t('orders.customer')" width="220">
          <template #default="{ row }">
            {{ row.customers?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column :label="$t('orders.country')" width="100">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ row.customers?.country }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('orders.channel')" width="100">
          <template #default="{ row }">{{ row.customers?.channel }}</template>
        </el-table-column>
        <el-table-column prop="order_date" :label="$t('orders.orderDate')" width="120" />
        <el-table-column prop="status" :label="$t('orders.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">
              {{ $t(`status.${row.status}`) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="total_amount" :label="$t('orders.amount')" width="130" align="right">
          <template #default="{ row }">
            <span style="font-weight:600">${{ Number(row.total_amount).toLocaleString() }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('orders.action')" width="100" fixed="right">
          <template #default="{ row }">
            <el-button size="small" text type="primary" @click="$router.push(`/orders/${row.id}`)">
              {{ $t('orders.detail') }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-if="total > 0"
        style="margin-top: 16px; justify-content: flex-end"
        layout="total, sizes, prev, pager, next"
        :total="total"
        :page-size="filters.pageSize"
        :current-page="filters.page"
        :page-sizes="[10, 20, 50]"
        @size-change="(s) => { filters.pageSize = s; search() }"
        @current-change="(p) => { filters.page = p; search() }"
      />
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getOrders } from '../api/postgrest'

const STATUS_KEYS = ['pending', 'confirmed', 'shipped', 'delivered', 'cancelled']
const COUNTRY_VALUES = ['US', 'UK', 'Germany', 'Japan', 'Brazil', 'Australia', 'UAE', 'South Korea', 'India', 'France']

const orders = ref([])
const loading = ref(false)
const total = ref(0)
const dateRange = ref(null)

const filters = reactive({
  keyword: '',
  status: '',
  country: '',
  page: 1,
  pageSize: 20,
})

function statusType(s) {
  return { pending: 'info', confirmed: 'warning', shipped: '', delivered: 'success', cancelled: 'danger' }[s] || 'info'
}

async function search() {
  loading.value = true
  try {
    const params = { ...filters }
    if (dateRange.value) {
      params.dateFrom = dateRange.value[0]
      params.dateTo = dateRange.value[1]
    }
    const res = await getOrders(params)
    orders.value = res.data
    total.value = res.total || res.data.length
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  Object.assign(filters, { keyword: '', status: '', country: '', page: 1, pageSize: 20 })
  dateRange.value = null
  search()
}

onMounted(search)
</script>

<style scoped>
.filter-card :deep(.el-form-item) { margin-bottom: 0; }
</style>
