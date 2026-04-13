<template>
  <div class="dashboard">
    <!-- Top stat cards -->
    <el-row :gutter="16" class="stat-cards">
      <el-col :span="6" v-for="card in statCards" :key="card.label">
        <el-card shadow="hover">
          <div class="stat-card">
            <div class="stat-value">{{ card.value }}</div>
            <div class="stat-label">{{ card.label }}</div>
            <div class="stat-extra" v-if="card.extra">{{ card.extra }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Charts row -->
    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="16">
        <el-card :header="t('dashboard.trendTitle')">
          <v-chart :option="trendOption" style="height: 350px" autoresize />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card :header="t('dashboard.statusTitle')">
          <v-chart :option="statusOption" style="height: 350px" autoresize />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div style="display:flex;justify-content:space-between;align-items:center">
              <span>{{ t('dashboard.countryTitle') }}</span>
              <el-select v-model="selectedMonth" size="small" style="width:160px" @change="loadCountryRanking">
                <el-option v-for="m in months" :key="m" :label="m" :value="m" />
              </el-select>
            </div>
          </template>
          <v-chart :option="countryOption" style="height: 320px" autoresize />
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card :header="t('dashboard.productTop')">
          <v-chart :option="productOption" style="height: 320px" autoresize />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { BarChart, LineChart, PieChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent, TitleComponent } from 'echarts/components'
import {
  getMonthlyDashboard,
  getOrderStatusSummary,
  getCountryRanking,
  getProductRanking,
} from '../api/postgrest'

use([CanvasRenderer, BarChart, LineChart, PieChart, GridComponent, TooltipComponent, LegendComponent, TitleComponent])

const { t } = useI18n()

const dashboard = ref([])
const statusData = ref([])
const countryData = ref([])
const productData = ref([])
const selectedMonth = ref('')
const months = ref([])

const statCards = computed(() => {
  if (!dashboard.value.length) return []
  const latest = dashboard.value[0]
  const prev = dashboard.value[1]
  const totalRevenue = dashboard.value.reduce((s, d) => s + Number(d.total_revenue), 0)
  const totalOrders = dashboard.value.reduce((s, d) => s + Number(d.order_count), 0)
  return [
    {
      label: t('dashboard.monthRevenue'),
      value: `$${Number(latest.total_revenue).toLocaleString()}`,
      extra: prev ? t('dashboard.lastMonth', { amount: `$${Number(prev.total_revenue).toLocaleString()}` }) : '',
    },
    {
      label: t('dashboard.monthOrders'),
      value: latest.order_count,
      extra: t('dashboard.avgOrder', { amount: `$${Number(latest.avg_order_value).toLocaleString()}` }),
    },
    {
      label: t('dashboard.activeCustomers'),
      value: latest.active_customers,
      extra: t('dashboard.thisMonth'),
    },
    {
      label: t('dashboard.totalRevenue'),
      value: `$${totalRevenue.toLocaleString()}`,
      extra: t('dashboard.ordersTotal', { count: totalOrders }),
    },
  ]
})

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  legend: { data: [t('chart.revenue'), t('chart.orders')] },
  grid: { left: 60, right: 40, bottom: 30 },
  xAxis: { type: 'category', data: [...dashboard.value].reverse().map((d) => d.month.slice(0, 7)) },
  yAxis: [
    { type: 'value', name: t('chart.revenueAxis'), axisLabel: { formatter: (v) => (v / 1000).toFixed(0) + 'K' } },
    { type: 'value', name: t('chart.ordersAxis'), position: 'right' },
  ],
  series: [
    {
      name: t('chart.revenue'),
      type: 'bar',
      data: [...dashboard.value].reverse().map((d) => Number(d.total_revenue)),
      itemStyle: { color: '#409EFF' },
    },
    {
      name: t('chart.orders'),
      type: 'line',
      yAxisIndex: 1,
      data: [...dashboard.value].reverse().map((d) => d.order_count),
      itemStyle: { color: '#67C23A' },
    },
  ],
}))

const statusOption = computed(() => ({
  tooltip: { trigger: 'item' },
  series: [{
    type: 'pie',
    radius: ['40%', '70%'],
    label: { formatter: '{b}\n{c}' },
    data: statusData.value.map((d) => ({
      name: t(`status.${d.status}`),
      value: d.count,
    })),
  }],
}))

const countryOption = computed(() => {
  const sorted = [...countryData.value].sort((a, b) => Number(b.monthly_sales) - Number(a.monthly_sales))
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 100, right: 20, bottom: 30 },
    xAxis: { type: 'value', axisLabel: { formatter: (v) => (v / 1000).toFixed(0) + 'K' } },
    yAxis: { type: 'category', data: sorted.map((d) => d.country) },
    series: [{
      type: 'bar',
      data: sorted.map((d) => Number(d.monthly_sales)),
      itemStyle: { color: '#E6A23C' },
      label: { show: true, position: 'right', formatter: (p) => '$' + (p.value / 1000).toFixed(1) + 'K' },
    }],
  }
})

const productOption = computed(() => {
  const top10 = productData.value.slice(0, 10)
  const reversed = [...top10].reverse()
  return {
    tooltip: { trigger: 'axis' },
    grid: { left: 200, right: 40, bottom: 30 },
    xAxis: { type: 'value', name: t('chart.unitsSold') },
    yAxis: { type: 'category', data: reversed.map((d) => d.product_name.length > 25 ? d.product_name.slice(0, 25) + '...' : d.product_name) },
    series: [{
      type: 'bar',
      data: reversed.map((d) => Number(d.total_sold)),
      itemStyle: { color: '#F56C6C' },
      label: { show: true, position: 'right' },
    }],
  }
})

async function loadCountryRanking() {
  const res = await getCountryRanking({ month: selectedMonth.value })
  countryData.value = res.data
}

onMounted(async () => {
  const [dashRes, statusRes, productRes] = await Promise.all([
    getMonthlyDashboard(),
    getOrderStatusSummary(),
    getProductRanking({ orderBy: 'total_sold', limit: 10 }),
  ])
  dashboard.value = dashRes.data
  statusData.value = statusRes.data
  productData.value = productRes.data

  months.value = dashRes.data.map((d) => d.month.slice(0, 10))
  if (months.value.length) {
    selectedMonth.value = months.value[0]
    await loadCountryRanking()
  }
})
</script>

<style scoped>
.dashboard { padding: 0; }
.stat-card { text-align: center; padding: 8px 0; }
.stat-value { font-size: 28px; font-weight: 700; color: #303133; }
.stat-label { font-size: 14px; color: #909399; margin-top: 4px; }
.stat-extra { font-size: 12px; color: #c0c4cc; margin-top: 4px; }
</style>
