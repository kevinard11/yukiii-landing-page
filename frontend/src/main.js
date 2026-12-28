// Membuat dan memasang aplikasi Vue pada elemen root halaman.
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { restoreAuthSession } from './stores/authSession.js'

// Muat stylesheet per tanggung jawab agar aturan visual tidak menumpuk di satu file.
import './styles/base.css'
import './styles/navigation.css'
import './styles/home.css'
import './styles/projects.css'
import './styles/projects-page.css'
import './styles/portfolio.css'
import './styles/portfolio-page.css'
import './styles/features.css'
import './styles/site-chrome.css'
import './styles/pages.css'
import './styles/profile-page.css'
import './styles/auth-pages.css'
import './styles/dashboard.css'
import './styles/dashboard-overview.css'
import './styles/relation-picker.css'
import './styles/todo-page.css'
import './styles/pages-page.css'
import './styles/album-page.css'
import './styles/authenticated-layout.css'
import './styles/notifications.css'
import './styles/global-search.css'
import './styles/trash-page.css'
import './styles/snippet-page.css'
import './styles/audit-page.css'
import './styles/admin-settings.css'
import './styles/user-profile.css'
import './styles/responsive.css'
import './styles/public-theme.css'

// Pasang router sebelum mount agar URL awal langsung menampilkan halaman yang sesuai.
createApp(App).use(router).mount('#app')
// Periksa cookie secara asynchronous agar header publik dapat menampilkan sesi yang masih aktif.
void restoreAuthSession()
