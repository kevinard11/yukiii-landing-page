import { computed, onMounted, onUnmounted, ref } from "vue";

const storageKey = "kevinside.public-theme";

// Gunakan preferensi perangkat sampai pengguna memilih tema sendiri.
export function usePublicTheme() {
  const systemPreference = window.matchMedia("(prefers-color-scheme: dark)");
  const systemTheme = ref(systemPreference.matches ? "dark" : "light");
  const preference = ref(null);

  try {
    const saved = window.localStorage.getItem(storageKey);
    if (saved === "dark" || saved === "light") preference.value = saved;
  } catch {
    // Jika penyimpanan diblokir, pilihan tetap berlaku selama halaman terbuka.
  }

  const theme = computed(() => preference.value ?? systemTheme.value);

  function updateSystemTheme(event) {
    systemTheme.value = event.matches ? "dark" : "light";
  }

  onMounted(() => systemPreference.addEventListener("change", updateSystemTheme));
  onUnmounted(() => systemPreference.removeEventListener("change", updateSystemTheme));

  function toggleTheme() {
    preference.value = theme.value === "dark" ? "light" : "dark";
    try {
      window.localStorage.setItem(storageKey, preference.value);
    } catch {
      // Tema tetap berubah di tab ini.
    }
  }

  return { theme, toggleTheme };
}
