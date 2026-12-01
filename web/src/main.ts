import { createApp } from 'vue'
import { createPinia } from 'pinia'
import 'virtual:uno.css'
import './styles/index.css'

import App from './App.vue'
import router from './router'
import { applyFavicon } from './assets/logo'

applyFavicon()

const app = createApp(App)

app.use(createPinia())
app.use(router)

app.mount('#app')
