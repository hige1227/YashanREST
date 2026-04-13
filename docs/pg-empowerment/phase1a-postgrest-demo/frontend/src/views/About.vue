<template>
  <div class="about">
    <!-- Header -->
    <el-card>
      <template #header>
        <div style="display:flex;align-items:center;gap:8px">
          <el-icon :size="20"><InfoFilled /></el-icon>
          <span>{{ $t('about.title') }}</span>
        </div>
      </template>

      <h2>{{ $t('about.heading') }}</h2>
      <p style="color:#909399;margin-top:8px">{{ $t('about.subtitle') }}</p>

      <el-divider />

      <!-- Comparison Table -->
      <h3>{{ $t('about.comparison') }}</h3>
      <el-table :data="comparisonRows" stripe size="small" style="margin-top:12px">
        <el-table-column prop="item" :label="$t('about.compItem')" width="200" />
        <el-table-column prop="traditional" width="320">
          <template #header>
            <span style="color:#F56C6C">{{ $t('about.compTraditional') }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="postgrest">
          <template #header>
            <span style="color:#67C23A">{{ $t('about.compPostgrest') }}</span>
          </template>
        </el-table-column>
      </el-table>

      <el-divider />

      <!-- Architecture -->
      <h3>{{ $t('about.architecture') }}</h3>
      <el-descriptions :column="1" border style="margin-top:12px">
        <el-descriptions-item :label="$t('about.database')">{{ $t('about.databaseDesc') }}</el-descriptions-item>
        <el-descriptions-item :label="$t('about.apiLayer')">{{ $t('about.apiLayerDesc') }}</el-descriptions-item>
        <el-descriptions-item :label="$t('about.frontend')">{{ $t('about.frontendDesc') }}</el-descriptions-item>
        <el-descriptions-item :label="$t('about.i18n')">{{ $t('about.i18nDesc') }}</el-descriptions-item>
        <el-descriptions-item :label="$t('about.deployment')">{{ $t('about.deploymentDesc') }}</el-descriptions-item>
        <el-descriptions-item :label="$t('about.javaCode')">
          <span style="font-weight:700;color:#F56C6C;font-size:16px">{{ $t('about.javaCodeDesc') }}</span>
        </el-descriptions-item>
      </el-descriptions>

      <el-divider />

      <!-- How PostgREST Works -->
      <h3>{{ $t('about.howItWorks') }}</h3>
      <p>{{ $t('about.howItWorksDesc') }}</p>
      <el-timeline style="margin-top:16px">
        <el-timeline-item type="primary" :timestamp="$t('about.howStep1Title')" placement="top">
          {{ $t('about.howStep1Desc') }}
        </el-timeline-item>
        <el-timeline-item type="success" :timestamp="$t('about.howStep2Title')" placement="top">
          {{ $t('about.howStep2Desc') }}
        </el-timeline-item>
        <el-timeline-item type="warning" :timestamp="$t('about.howStep3Title')" placement="top">
          {{ $t('about.howStep3Desc') }}
        </el-timeline-item>
        <el-timeline-item type="danger" :timestamp="$t('about.howStep4Title')" placement="top">
          {{ $t('about.howStep4Desc') }}
        </el-timeline-item>
      </el-timeline>

      <el-divider />

      <!-- Highlights -->
      <h3>{{ $t('about.highlights') }}</h3>
      <el-row :gutter="16" style="margin-top:16px">
        <el-col :span="8" v-for="h in highlights" :key="h.title">
          <el-card shadow="hover" style="height:100%">
            <template #header>
              <div style="display:flex;align-items:center;gap:6px">
                <el-icon :color="h.color"><component :is="h.icon" /></el-icon>
                <strong>{{ h.title }}</strong>
              </div>
            </template>
            <p style="font-size:13px;color:#606266;line-height:1.8">{{ h.desc }}</p>
          </el-card>
        </el-col>
      </el-row>

      <el-divider />

      <!-- Production Notes -->
      <h3>{{ $t('about.prodNotes') }}</h3>
      <el-alert :title="$t('about.prodNotesTitle')" type="info" show-icon :closable="false" style="margin-top:12px">
        <p>{{ $t('about.prodNotesDesc') }}</p>
      </el-alert>

      <el-divider />

      <!-- Data -->
      <h3>{{ $t('about.data') }}</h3>
      <p>{{ $t('about.dataDesc') }}</p>
      <p>{{ $t('about.dataRange') }}</p>

      <el-divider />

      <!-- API Endpoints -->
      <h3>{{ $t('about.apiEndpoints') }}</h3>
      <el-table :data="apiEndpoints" stripe size="small" style="margin-top:12px">
        <el-table-column prop="method" :label="$t('about.method')" width="80">
          <template #default="{ row }">
            <el-tag :type="row.method === 'GET' ? 'success' : 'warning'" size="small">{{ row.method }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="path" :label="$t('about.path')" width="260">
          <template #default="{ row }">
            <code>{{ row.path }}</code>
          </template>
        </el-table-column>
        <el-table-column prop="desc" :label="$t('about.description')" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const comparisonRows = computed(() => [
  { item: t('about.compDashboard'), traditional: 'Controller → Service → DAO → SQL', postgrest: t('about.compDashboardPg') },
  { item: t('about.compCrud'), traditional: t('about.compCrudTraditional'), postgrest: t('about.compCrudPg') },
  { item: t('about.compFilter'), traditional: t('about.compFilterTraditional'), postgrest: t('about.compFilterPg') },
  { item: t('about.compSpecs'), traditional: t('about.compSpecsTraditional'), postgrest: t('about.compSpecsPg') },
  { item: t('about.compCode'), traditional: '~2000+ lines', postgrest: t('about.compCodePg') },
  { item: t('about.compDeploy'), traditional: 'JDK + Maven + Tomcat + ...', postgrest: 'docker compose up -d' },
])

const highlights = computed(() => [
  { icon: 'Connection', color: '#409EFF', title: t('about.highlight1Title'), desc: t('about.highlight1Desc') },
  { icon: 'DataAnalysis', color: '#67C23A', title: t('about.highlight2Title'), desc: t('about.highlight2Desc') },
  { icon: 'Coin', color: '#E6A23C', title: t('about.highlight3Title'), desc: t('about.highlight3Desc') },
  { icon: 'Timer', color: '#F56C6C', title: t('about.highlight4Title'), desc: t('about.highlight4Desc') },
  { icon: 'ChatLineRound', color: '#909399', title: t('about.highlight5Title'), desc: t('about.highlight5Desc') },
  { icon: 'Box', color: '#8B5CF6', title: t('about.highlight6Title'), desc: t('about.highlight6Desc') },
])

const apiEndpoints = computed(() => [
  { method: 'GET', path: '/orders', desc: t('about.apiOrders') },
  { method: 'GET', path: '/order_details', desc: t('about.apiOrderDetails') },
  { method: 'GET', path: '/customers', desc: t('about.apiCustomers') },
  { method: 'GET', path: '/products', desc: t('about.apiProducts') },
  { method: 'GET', path: '/monthly_dashboard', desc: t('about.apiDashboard') },
  { method: 'GET', path: '/country_sales_ranking', desc: t('about.apiCountryRanking') },
  { method: 'GET', path: '/product_ranking', desc: t('about.apiProductRanking') },
  { method: 'GET', path: '/channel_analysis', desc: t('about.apiChannelAnalysis') },
  { method: 'GET', path: '/order_status_summary', desc: t('about.apiStatusSummary') },
  { method: 'POST', path: '/orders', desc: t('about.apiCreateOrder') },
  { method: 'PATCH', path: '/orders?id=eq.{id}', desc: t('about.apiUpdateOrder') },
])
</script>

<style scoped>
.about h2 { font-size: 22px; }
.about h3 { font-size: 16px; color: #303133; }
.about p { line-height: 1.8; color: #606266; margin-top: 8px; }
code { background: #f5f7fa; padding: 2px 6px; border-radius: 3px; font-size: 12px; }
</style>
