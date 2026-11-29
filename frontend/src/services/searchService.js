// searchService menyediakan satu akses frontend untuk pencarian lintas fitur.
import { requestJson } from "./apiClient.js";

// searchWorkspace meminta hasil To-Do dan Pages beserta entitas tertaut yang cocok.
export function searchWorkspace(query) {
  const params = new URLSearchParams({ q: query });
  return requestJson(`/search?${params.toString()}`);
}
