<template>
  <el-config-provider :locale="elementLocale">
    <el-container class="app-container">
      <el-aside width="200px" class="app-aside">
        <div class="logo">
          <el-icon :size="24"><DataAnalysis /></el-icon>
          <span>{{ $t('app.title') }}</span>
        </div>
        <el-menu
          :default-active="$route.path"
          router
          background-color="#001529"
          text-color="#ffffffa6"
          active-text-color="#ffffff"
        >
          <el-menu-item
            v-for="r in menuRoutes"
            :key="r.path"
            :index="r.path"
          >
            <el-icon><component :is="r.meta.icon" /></el-icon>
            <span>{{ $t(r.meta.title) }}</span>
          </el-menu-item>
        </el-menu>
        <div class="aside-footer">
          <el-tag type="info" size="small">PG + PostgREST</el-tag>
          <div class="aside-footer-text">{{ $t('app.slogan') }}</div>
        </div>
      </el-aside>
      <el-container>
        <el-header class="app-header">
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">{{ $t('app.home') }}</el-breadcrumb-item>
            <el-breadcrumb-item>{{ $route.meta.title ? $t($route.meta.title) : '' }}</el-breadcrumb-item>
          </el-breadcrumb>
          <div class="header-right">
            <el-select
              :model-value="locale"
              size="small"
              style="width: 90px"
              @change="onLocaleChange"
            >
              <el-option
                v-for="loc in SUPPORTED_LOCALES"
                :key="loc.value"
                :label="loc.label"
                :value="loc.value"
              />
            </el-select>
            <el-tag effect="plain" size="small">{{ $t('app.demo') }}</el-tag>
          </div>
        </el-header>
        <el-main class="app-main">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </el-config-provider>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { elementLocale, setLocale, SUPPORTED_LOCALES } from './locales'

const router = useRouter()
const { locale } = useI18n()

const menuRoutes = computed(() =>
  router.options.routes.filter((r) => r.meta && !r.meta.hidden)
)

function onLocaleChange(val) {
  setLocale(val)
}
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }

html, body, #app {
  height: 100%;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
}

.app-container { height: 100%; }

.app-aside {
  background: #001529;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  border-bottom: 1px solid #ffffff1a;
}

.el-menu { border-right: none; flex: 1; }

.aside-footer {
  padding: 16px;
  text-align: center;
  border-top: 1px solid #ffffff1a;
}

.aside-footer-text {
  color: #ffffff66;
  font-size: 12px;
  margin-top: 4px;
}

.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #f0f0f0;
  background: #fff;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.app-main {
  background: #f5f7fa;
  overflow-y: auto;
}
</style>
