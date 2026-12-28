<script setup>
import { computed, onMounted, ref } from "vue";
import { assignRole, deleteRole, listPermissions, listRoleAssignees, listRoles, saveRole } from "../services/rbacService.js";
import { authSession } from "../stores/authSession.js";
import { can } from "../stores/permissions.js";
import TOTPSettings from "../components/TOTPSettings.vue";
import "../styles/roles-page.css";

const roles = ref([]);
const users = ref([]);
const catalog = ref([]);
// null berarti belum memilih role, sementara 0 hanya dipakai saat membuat role baru.
const selected = ref(null);
const permissionsExpanded = ref(false);
const assignment = ref({ userID: "", roleID: "" });
const form = ref({ role_name: "", role_description: "", permissions: [] });
const busy = ref(false);
const message = ref("");
const error = ref("");
const isAdmin = computed(() => authSession.user?.role?.role_name === "admin");
const selectedRole = computed(() => roles.value.find((role) => role.role_id === selected.value));
const actionLabels = { revoke: "Cabut sesi", read: "Baca", create: "Buat", edit: "Edit", delete: "Hapus", assign: "Tetapkan role", restore: "Pulihkan", read_shared: "Baca snippet bersama" };
const featureLabels = {
  exams: "Ujian Soal", roles: "RBAC", calendar: "Kalender", todos: "To-Do", pages: "Pages", albums: "Album", snippets: "Snippet",
  dashboard: "Dashboard", dashboard_calendar: "Dashboard · Kalender", audit_logs: "Audit Log", healthcheck_backend: "Healthcheck · Backend",
  sessions: "Sesi pengguna",
  healthcheck_minesweeper: "Healthcheck · Minesweeper", minesweeper: "Minesweeper", capsah: "Capsah",
  healthcheck_frontend: "Healthcheck · Frontend", healthcheck_nginx: "Healthcheck · Nginx", healthcheck_traefik: "Healthcheck · Traefik",
  healthcheck_minio: "Healthcheck · MinIO", healthcheck_wazuh: "Healthcheck · Wazuh",
  trash: "Trash", system: "System",
};

function managesAccess(role) {
  return role?.permissions.some(({ feature }) => feature === "roles");
}

// UI meniru batas delegasi untuk menghindari tombol yang pasti ditolak backend.
const editable = computed(() => {
  if (selected.value === null) return false;
  if (selected.value === 0) return can("roles", "create");
  if (selectedRole.value?.role_name === "admin") return false;
  if (!isAdmin.value && (selectedRole.value?.role_name === "user" || managesAccess(selectedRole.value))) return false;
  return can("roles", "edit");
});
const removable = computed(() => can("roles", "delete") && selectedRole.value
  && !["admin", "user"].includes(selectedRole.value.role_name)
  && (isAdmin.value || !managesAccess(selectedRole.value)));
const assignableRoles = computed(() => roles.value.filter((role) =>
  isAdmin.value || (role.role_name !== "admin" && !managesAccess(role))));
const choices = computed(() => catalog.value.filter(({ feature }) =>
  feature !== "roles" || isAdmin.value || managesAccess(selectedRole.value)));
const permissionIndex = computed(() => new Map(form.value.permissions.map((item) => [keyFor(item), item])));
const missingTargets = computed(() => form.value.permissions.find((item) => item.scope === "role" && !item.target_role_ids.length));

function keyFor(item) {
  return `${item.feature}:${item.action}`;
}

// Salin daftar target supaya perubahan pada form tidak mengubah data yang sudah tersimpan.
function selectRole(id) {
  selected.value = id;
  permissionsExpanded.value = id !== null;
  const role = roles.value.find((entry) => entry.role_id === id);
  form.value = role
    ? { role_name: role.role_name, role_description: role.role_description, permissions: role.permissions.map((item) => ({ ...item, target_role_ids: [...item.target_role_ids] })) }
    : { role_name: "", role_description: "", permissions: [] };
}

function selectExistingRole(event) {
  const value = event.target.value;
  selectRole(value === "" ? null : Number(value));
}

function togglePermission(choice, checked) {
  if (checked) {
    form.value.permissions.push({
      feature: choice.feature, action: choice.action, scope: choice.feature === "roles" ? "all" : "own", target_role_ids: [],
    });
    // Izin baca membuka halaman pengelolaan agar aksi lain dapat digunakan lewat UI.
    if (choice.feature === "roles" && choice.action !== "read" && !permissionIndex.value.has("roles:read")) {
      form.value.permissions.push({ feature: "roles", action: "read", scope: "all", target_role_ids: [] });
    }
  } else {
    form.value.permissions = form.value.permissions.filter((item) => keyFor(item) !== keyFor(choice)
      && !(choice.feature === "roles" && choice.action === "read" && item.feature === "roles"));
  }
}

function supportsOwner(choice) {
  return choice.feature !== "roles" && !["create", "read_shared"].includes(choice.action) && !choice.feature.startsWith("healthcheck_");
}

function setScope(item, scope) {
  item.scope = scope;
  if (scope !== "role") item.target_role_ids = [];
}

async function run(action) {
  busy.value = true;
  message.value = error.value = "";
  try { await action(); }
  catch (cause) { error.value = cause.message; }
  finally { busy.value = false; }
}

onMounted(() => run(async () => {
  [roles.value, catalog.value, users.value] = await Promise.all([
    listRoles(), listPermissions(), isAdmin.value && can("roles", "assign") ? listRoleAssignees() : Promise.resolve([]),
  ]);
}));

function submit() {
  if (!editable.value) return;
  if (missingTargets.value) {
    const item = missingTargets.value;
    error.value = `Pilih minimal satu role pemilik untuk ${featureLabels[item.feature]} · ${actionLabels[item.action]}.`;
    document.getElementById(`targets-${keyFor(item)}`)?.focus();
    return;
  }
  return run(async () => {
    const result = await saveRole({ ...form.value, role_id: selected.value });
    roles.value = await listRoles();
    selectRole(result.role_id);
    message.value = "Role tersimpan.";
  });
}

function remove() {
  if (!window.confirm(`Nonaktifkan role ${form.value.role_name}?`)) return;
  return run(async () => {
    await deleteRole(selected.value);
    roles.value = await listRoles();
    selectRole(null);
    message.value = "Role dinonaktifkan.";
  });
}

function assign() {
  // Konfirmasi menjelaskan bahwa role Administrator mendapat semua izin.
  const role = assignableRoles.value.find((item) => item.role_id === assignment.value.roleID);
  if (role?.role_name === "admin") {
    const username = users.value.find((item) => item.user_id === assignment.value.userID)?.username;
    if (!window.confirm(`Jadikan ${username} Administrator dengan semua izin?`)) return;
  }
  return run(async () => {
    await assignRole(assignment.value.userID, assignment.value.roleID);
    users.value = await listRoleAssignees();
    assignment.value = { userID: "", roleID: "" };
    message.value = "Role pengguna diperbarui.";
  });
}
</script>

<template>
  <main class="admin-settings-page roles-page">
    <div class="admin-settings-content">
      <header class="admin-settings-heading">
        <div><h1>RBAC</h1><p>Atur tindakan dan data yang dapat diakses tiap role.</p></div>
      </header>
      <p v-if="error" class="admin-settings-alert is-error" role="alert">{{ error }}</p>
      <p v-if="message" class="admin-settings-alert is-success" role="status">{{ message }}</p>

      <section class="admin-settings-card roles-card">
        <header class="roles-card-heading">
          <div><h2>Izin role</h2><p>Ubah akses role yang ada atau buat role untuk kebutuhan tertentu.</p></div>
          <button v-if="can('roles', 'create')" type="button" class="roles-button roles-button-secondary" :disabled="busy" @click="selectRole(0)">＋ Buat role</button>
        </header>
        <div class="roles-card-heading roles-permission-controls">
          <label for="role-to-edit">Role
            <select id="role-to-edit" class="roles-select" :value="selected ?? ''" :disabled="busy" @change="selectExistingRole">
              <option value="">Pilih role</option>
              <option v-if="selected === 0" :value="0">Role baru</option>
              <option v-for="role in roles" :key="role.role_id" :value="role.role_id">{{ role.role_name }}</option>
            </select>
          </label>
          <button v-if="selected !== null" type="button" class="roles-button roles-button-secondary roles-permission-toggle"
            :aria-expanded="permissionsExpanded" aria-controls="role-permissions-editor"
            :aria-label="permissionsExpanded ? 'Ciutkan izin' : 'Tampilkan izin'"
            @click="permissionsExpanded = !permissionsExpanded">
            <span aria-hidden="true">{{ permissionsExpanded ? "↑" : "↓" }}</span>
          </button>
        </div>
        <p v-if="selected === null" class="roles-note">Pilih role untuk melihat izinnya.</p>
        <form v-else v-show="permissionsExpanded" id="role-permissions-editor" @submit.prevent="submit">
          <div class="roles-field-grid">
            <label>Nama <input v-model.trim="form.role_name" required maxlength="64" :readonly="!editable || selectedRole?.role_name === 'user'" /></label>
            <label>Deskripsi <input v-model.trim="form.role_description" required maxlength="500" :readonly="!editable" /></label>
          </div>
          <p v-if="selectedRole?.role_name === 'admin'" class="roles-note">Admin bawaan memiliki semua izin. Role ini dilindungi agar akses pengelolaan selalu tersedia.</p>
          <p v-else-if="!editable" class="roles-note">Anda dapat melihat izin role ini.</p>
          <p v-else class="roles-note">Aktifkan aksi untuk memilih cakupan. Pilih satu atau beberapa role pemilik jika menggunakan cakupan Role tertentu.</p>

          <div class="roles-matrix-wrap">
            <table class="roles-matrix">
              <thead><tr><th scope="col">Fitur</th><th scope="col">Aksi</th><th scope="col">Izinkan</th><th scope="col">Cakupan data</th></tr></thead>
              <tbody>
                <tr v-for="choice in choices" :key="keyFor(choice)">
                  <th scope="row">{{ featureLabels[choice.feature] || choice.feature }}</th>
                  <td>{{ actionLabels[choice.action] || choice.action }}</td>
                  <td><input type="checkbox" :aria-label="`${featureLabels[choice.feature]} · ${actionLabels[choice.action]}`" :disabled="!editable || busy" :checked="permissionIndex.has(keyFor(choice))" @change="togglePermission(choice, $event.target.checked)" /></td>
                  <td>
                    <template v-if="permissionIndex.has(keyFor(choice)) && supportsOwner(choice)">
                      <select class="roles-select" :value="permissionIndex.get(keyFor(choice)).scope" :disabled="!editable || busy" :aria-label="`Cakupan ${featureLabels[choice.feature]} · ${actionLabels[choice.action]}`" @change="setScope(permissionIndex.get(keyFor(choice)), $event.target.value)">
                        <option value="own">Milik sendiri</option><option value="all">Semua pengguna</option><option value="role">Role tertentu</option>
                      </select>
                      <details v-if="permissionIndex.get(keyFor(choice)).scope === 'role'" class="roles-targets">
                        <summary :id="`targets-${keyFor(choice)}`">{{ permissionIndex.get(keyFor(choice)).target_role_ids.length ? `${permissionIndex.get(keyFor(choice)).target_role_ids.length} role dipilih` : "Pilih role pemilik" }}</summary>
                        <div class="roles-target-list">
                          <label v-for="role in roles" :key="role.role_id">
                            <input v-model="permissionIndex.get(keyFor(choice)).target_role_ids" type="checkbox" :value="role.role_id" :disabled="!editable || busy" /> {{ role.role_name }}
                          </label>
                        </div>
                      </details>
                    </template>
                    <span v-else class="roles-note">{{ permissionIndex.has(keyFor(choice)) ? "Tidak perlu cakupan" : "—" }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <footer v-if="editable || removable" class="roles-card-actions">
            <button v-if="removable" class="roles-button roles-button-danger" type="button" :disabled="busy" @click="remove">Nonaktifkan role</button>
            <button v-if="editable" class="roles-button roles-button-primary" type="submit" :disabled="busy">{{ busy ? "Menyimpan…" : "Simpan izin" }}</button>
          </footer>
        </form>
      </section>

      <section v-if="isAdmin && can('roles', 'assign')" class="admin-settings-card roles-card">
        <header class="roles-card-heading"><div><h2>Tetapkan role ke pengguna</h2><p>Perubahan berlaku pada permintaan berikutnya.</p></div></header>
        <form @submit.prevent="assign">
          <div class="roles-field-grid">
            <label>Pengguna
              <select v-model.number="assignment.userID" class="roles-select" required :disabled="busy">
                <option value="" disabled>Pilih pengguna</option>
                <option v-for="user in users" :key="user.user_id" :value="user.user_id">{{ user.username }} ({{ user.role_name }})</option>
              </select>
            </label>
            <label>Role tujuan
              <select v-model.number="assignment.roleID" class="roles-select" required :disabled="busy">
                <option value="" disabled>Pilih role</option>
                <option v-for="role in assignableRoles" :key="role.role_id" :value="role.role_id">{{ role.role_name === "admin" ? "Administrator" : role.role_name }}</option>
              </select>
            </label>
          </div>
          <footer class="roles-card-actions"><button class="roles-button roles-button-primary" type="submit" :disabled="busy">Tetapkan role</button></footer>
        </form>
      </section>
      <TOTPSettings v-if="isAdmin" />
    </div>
  </main>
</template>
