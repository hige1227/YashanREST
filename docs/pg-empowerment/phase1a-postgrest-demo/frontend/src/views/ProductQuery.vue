<template>
  <div>
    <!-- Filters -->
    <el-card class="filter-card">
      <el-form :inline="true" @submit.prevent="search">
        <el-form-item :label="$t('products.category')">
          <el-select v-model="filters.category" clearable :placeholder="$t('products.all')" style="width:150px">
            <el-option v-for="c in CATEGORY_VALUES" :key="c" :label="$t(`category.${c}`)" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('products.name')">
          <el-input v-model="filters.keyword" :placeholder="$t('products.searchPlaceholder')" clearable style="width:200px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="search"><el-icon><Search /></el-icon> {{ $t('products.search') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-row :gutter="16" style="margin-top:16px">
      <!-- Product list -->
      <el-col :span="16">
        <el-card :header="$t('products.catalog')">
          <el-table :data="products" v-loading="loading" stripe>
            <el-table-column prop="sku" :label="$t('products.sku')" width="120" />
            <el-table-column prop="name" :label="$t('products.productName')" min-width="220" />
            <el-table-column prop="category" :label="$t('products.category')" width="120">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ row.category }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="$t('products.price')" width="100" align="right">
              <template #default="{ row }">${{ Number(row.unit_price).toLocaleString() }}</template>
            </el-table-column>
            <el-table-column :label="$t('products.specs')" min-width="300">
              <template #default="{ row }">
                <div class="specs-tags">
                  <el-tag
                    v-for="(val, key) in row.specs"
                    :key="key"
                    size="small"
                    effect="plain"
                    type="info"
                    style="margin: 2px"
                  >
                    {{ key }}: {{ val }}
                  </el-tag>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <!-- Right: product ranking -->
      <el-col :span="8">
        <el-card :header="$t('products.salesRanking')">
          <div v-for="(item, i) in ranking" :key="item.product_id" class="rank-item">
            <span class="rank-no" :class="{ 'rank-top': i < 3 }">{{ i + 1 }}</span>
            <div class="rank-info">
              <div class="rank-name">{{ item.product_name }}</div>
              <div class="rank-meta">
                <span>{{ $t('products.sold', { count: item.total_sold }) }}</span>
                <span style="margin-left:8px">{{ $t('products.revenue', { amount: '$' + Number(item.total_revenue).toLocaleString() }) }}</span>
              </div>
              <el-progress
                :percentage="i === 0 ? 100 : Math.round(item.total_sold / ranking[0].total_sold * 100)"
                :show-text="false"
                :stroke-width="6"
                style="margin-top:4px"
              />
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getProducts, getProductRanking } from '../api/postgrest'

const CATEGORY_VALUES = ['Slim', 'Standard', 'Fast Charge', 'Solar', 'MagSafe', 'Wireless', 'Power Station', 'Design', 'Outdoor']

const products = ref([])
const ranking = ref([])
const loading = ref(false)
const filters = reactive({ category: '', keyword: '' })

async function search() {
  loading.value = true
  try {
    const res = await getProducts(filters)
    products.value = res.data
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  const [, rankRes] = await Promise.all([
    search(),
    getProductRanking({ orderBy: 'total_sold', limit: 10 }),
  ])
  ranking.value = rankRes.data
})
</script>

<style scoped>
.filter-card :deep(.el-form-item) { margin-bottom: 0; }
.rank-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid #f0f0f0;
}
.rank-item:last-child { border-bottom: none; }
.rank-no {
  width: 24px;
  height: 24px;
  line-height: 24px;
  text-align: center;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  background: #f0f0f0;
  color: #909399;
  flex-shrink: 0;
}
.rank-top { background: #409EFF; color: #fff; }
.rank-info { flex: 1; min-width: 0; }
.rank-name { font-size: 13px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.rank-meta { font-size: 12px; color: #909399; margin-top: 2px; }
.specs-tags { display: flex; flex-wrap: wrap; }
</style>
