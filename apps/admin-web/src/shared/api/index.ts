import { FetchHttpGateway } from "./http";
import { ShivrajeApi, type IShivrajeApi } from "./client";

const KEY = "accessToken";

export function getAccessToken() {
  return localStorage.getItem(KEY);
}

export function setSession(accessToken: string, refreshToken: string, userJson: string) {
  localStorage.setItem(KEY, accessToken);
  localStorage.setItem("refreshToken", refreshToken);
  localStorage.setItem("user", userJson);
}

export function clearSession() {
  localStorage.removeItem(KEY);
  localStorage.removeItem("refreshToken");
  localStorage.removeItem("user");
}

export function createApi(): IShivrajeApi {
  return new ShivrajeApi(new FetchHttpGateway("/api/v1", getAccessToken));
}

export const api: IShivrajeApi = createApi();
export type { IShivrajeApi } from "./client";
