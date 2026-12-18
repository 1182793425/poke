import { initializeUiScale } from './shared/ui-scale.js'
import { initializeThemes } from './shared/themes.js'
import { createApp } from 'vue'
import App from './App.vue'
import './styles/index.css'
initializeThemes()
initializeUiScale()
createApp(App).mount('#app')
