<script setup>
import { reactive, ref } from "vue";
import { updatePersonalProfile } from "../services/userService.js";

const props = defineProps({ account: { type: Object, required: true } });
const emit = defineEmits(["saved"]);
const draft = reactive({ hobbies: "", phone: "", job: "" });
const editing = ref(false);
const saving = ref(false);
const error = ref("");
const message = ref("");

function edit() {
  // Salin profil agar perubahan sebelum Simpan tidak ikut tampil di detail akun.
  for (const name of Object.keys(draft)) draft[name] = props.account.profile?.[name] ?? "";
  error.value = "";
  message.value = "";
  editing.value = true;
}

async function save() {
  if (saving.value) return;
  saving.value = true;
  error.value = "";
  try {
    const updated = await updatePersonalProfile(props.account.user_id, { ...draft });
    emit("saved", updated);
    editing.value = false;
    message.value = "Informasi pribadi disimpan.";
  } catch (cause) {
    error.value = cause.message || "Informasi pribadi tidak dapat disimpan.";
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <section class="user-profile-card profile-password" aria-labelledby="personal-profile-title">
    <header class="user-profile-section-heading">
      <h2 id="personal-profile-title">Informasi pribadi</h2>
      <button v-if="!editing" class="user-profile-action" type="button" @click="edit">Edit profil</button>
    </header>
    <form v-if="editing" @submit.prevent="save">
      <fieldset :disabled="saving">
        <label for="profile-hobbies">Hobi</label>
        <input id="profile-hobbies" v-model="draft.hobbies" maxlength="300">
        <label for="profile-phone">Nomor telepon</label>
        <input id="profile-phone" v-model="draft.phone" type="tel" autocomplete="tel" maxlength="40">
        <label for="profile-job">Pekerjaan</label>
        <input id="profile-job" v-model="draft.job" autocomplete="organization-title" maxlength="160">
        <div class="user-profile-form-actions">
          <button type="submit">{{ saving ? "Menyimpan…" : "Simpan profil" }}</button>
          <button type="button" class="user-profile-action" @click="editing = false">Batal</button>
        </div>
      </fieldset>
      <p v-if="error" class="profile-password-error" role="alert">{{ error }}</p>
    </form>
    <dl v-else class="user-profile-fields">
      <div><dt>Hobi</dt><dd>{{ account.profile?.hobbies || "Belum diisi" }}</dd></div>
      <div><dt>Nomor telepon</dt><dd>{{ account.profile?.phone || "Belum diisi" }}</dd></div>
      <div><dt>Pekerjaan</dt><dd>{{ account.profile?.job || "Belum diisi" }}</dd></div>
    </dl>
    <p v-if="message" role="status">{{ message }}</p>
  </section>
</template>
