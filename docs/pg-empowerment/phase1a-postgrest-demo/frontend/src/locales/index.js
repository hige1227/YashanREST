import { createI18n } from 'vue-i18n'
import { computed } from 'vue'
import en from './en'
import zhCN from './zh-CN'
import ptBR from './pt-BR'
import elEn from 'element-plus/es/locale/lang/en'
import elZhCn from 'element-plus/es/locale/lang/zh-cn'
import elPtBr from 'element-plus/es/locale/lang/pt-br'

const STORAGE_KEY = 'app-locale'
const savedLocale = localStorage.getItem(STORAGE_KEY) || 'en'

const i18n = createI18n({
  legacy: false,
  locale: savedLocale,
  fallbackLocale: 'en',
  messages: {
    en,
    'zh-CN': zhCN,
    'pt-BR': ptBR,
  },
})

const elementLocales = {
  en: elEn,
  'zh-CN': elZhCn,
  'pt-BR': elPtBr,
}

export const elementLocale = computed(
  () => elementLocales[i18n.global.locale.value] || elEn
)

export function setLocale(locale) {
  i18n.global.locale.value = locale
  localStorage.setItem(STORAGE_KEY, locale)
}

export const SUPPORTED_LOCALES = [
  { value: 'en', label: 'EN' },
  { value: 'zh-CN', label: '中文' },
  { value: 'pt-BR', label: 'PT-BR' },
]

export default i18n
