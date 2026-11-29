// Membuat dan memasang aplikasi Vue pada elemen root halaman.
import { createApp } from 'vue'
import App from './App.vue'
import './style.css'

// mount memasang komponen Vue utama pada elemen #app dari index.html.
createApp(App).mount('#app')
