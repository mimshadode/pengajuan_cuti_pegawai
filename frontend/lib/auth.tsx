"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  useSyncExternalStore,
} from "react";
import { ApiError, getProfile, login as loginRequest } from "@/lib/api";
import type { Profile } from "@/lib/types";

const TOKEN_KEY = "cuti_access_token";
const tokenListeners = new Set<() => void>();

function getStoredToken() {
  return typeof window === "undefined"
    ? null
    : window.sessionStorage.getItem(TOKEN_KEY);
}

function subscribeToToken(listener: () => void) {
  tokenListeners.add(listener);
  return () => tokenListeners.delete(listener);
}

function storeToken(token: string | null) {
  if (typeof window === "undefined") return;
  if (token) window.sessionStorage.setItem(TOKEN_KEY, token);
  else window.sessionStorage.removeItem(TOKEN_KEY);
  tokenListeners.forEach((listener) => listener());
}

function getServerToken() {
  return null;
}

interface AuthContextValue {
  profile: Profile | null;
  token: string | null;
  loading: boolean;
  error: string | null;
  signIn: (nip: string, password: string) => Promise<void>;
  signOut: () => void;
  refreshProfile: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [profile, setProfile] = useState<Profile | null>(null);
  const token = useSyncExternalStore(subscribeToToken, getStoredToken, getServerToken);
  const [error, setError] = useState<string | null>(null);
  const loading = Boolean(token && !profile && !error);

  const signOut = useCallback(() => {
    storeToken(null);
    setProfile(null);
    setError(null);
  }, []);

  const refreshProfile = useCallback(async () => {
    if (!token) return;
    const nextProfile = await getProfile(token);
    setProfile(nextProfile);
  }, [token]);

  useEffect(() => {
    const storedToken = getStoredToken();
    if (!storedToken) return;
    let active = true;
    getProfile(storedToken)
      .then((nextProfile) => {
        if (active) setProfile(nextProfile);
      })
      .catch((cause: unknown) => {
        const message =
          cause instanceof Error ? cause.message : "Sesi pengguna tidak dapat diperiksa.";
        if (active) setError(message);
        if (cause instanceof ApiError && cause.status === 401) {
          storeToken(null);
        }
      })
    return () => {
      active = false;
    };
  }, []);

  const signIn = useCallback(async (nip: string, password: string) => {
    setError(null);
    const result = await loginRequest(nip, password);
    try {
      const nextProfile = await getProfile(result.token);
      storeToken(result.token);
      setProfile(nextProfile);
      setError(null);
    } catch (cause) {
      throw cause;
    }
  }, []);

  const value = useMemo(
    () => ({ profile, token, loading, error, signIn, signOut, refreshProfile }),
    [profile, token, loading, error, signIn, signOut, refreshProfile],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth harus digunakan di dalam AuthProvider.");
  return value;
}
