import { create, createStore } from 'zustand'
import { persist } from 'zustand/middleware'

type Provider = "oauth_google"

type State = {
    authorized: boolean,
    accessToken: string | null
}

type Action = {
    reset: () => void
    auth: (provider: Provider) => void
    refresh: () => Promise<void>
}

let refreshRequest: Promise<Response> | null = null;
function fetchRefresh(): Promise<Response> {
    if (refreshRequest) {
        return refreshRequest;
    }
    refreshRequest = fetch(`${process.env.BUN_PUBLIC_API_URL}/auth/refresh`, {
        credentials: "include",
        method: "POST",
    }).finally(() => {
        refreshRequest = null;
    });
    return refreshRequest;
}

export const useAuth = create<State & Action>()(
    persist(
        (set) => ({
            authorized: false,
            accessToken: null,

            reset: () => {
                set(() => ({ authorized: false, accessToken: null }));
            },

            auth: (provider: Provider) => {
                if (provider === "oauth_google") {
                    window.location.href = `${process.env.BUN_PUBLIC_API_URL}/auth/google`
                }
            },

            refresh: async () => {
                try {
                    const response = await fetchRefresh();
                    if (!response.ok) {
                        set(() => ({ authorized: false, accessToken: null }));
                        return;
                    }
                    const body = await response.json();
                    set(() => ({ authorized: true, accessToken: body.access_token }));
                } catch {
                    set(() => ({ authorized: false, accessToken: null }));
                }
            }
        }),
        {
            name: 'auth-state',
            partialize: (state) => ({ authorized: state.authorized }),
        }
    )
)