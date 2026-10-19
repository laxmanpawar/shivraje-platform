import type { User } from "../api/types";
import { clearSession } from "../api";

export function currentUser(): User | null {
  const raw = localStorage.getItem("user");
  return raw ? (JSON.parse(raw) as User) : null;
}

export function logout() {
  clearSession();
}
