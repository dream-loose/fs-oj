import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './style.css'
import { applyBackground, applyPrimary, loadBackground, loadPrimary } from './utils/theme'

// 先套用本地保存的主题色与背景图，避免首屏闪一下默认绿
applyPrimary(loadPrimary())
applyBackground(loadBackground())

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
