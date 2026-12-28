import { ref } from "vue";
import { clearAuthSession } from "../stores/authSession.js";

export function useWorkspaceFeedback(router, fallback) {
  const errorMessage = ref("");
  const successMessage = ref("");

  async function handleRequestError(error) {
    errorMessage.value = error.message || fallback;
    if (error.status === 401) {
      clearAuthSession();
      await router.replace({ name: "login" });
    }
  }

  return { errorMessage, successMessage, handleRequestError };
}
