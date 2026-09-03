import { Singleflight } from '@/helpers/singleflight'
import { create, createStore } from 'zustand'
import { persist } from 'zustand/middleware'

type Provider = "oauth_google"

type State = {
    authorized: boolean,
    accessToken: string | null
}

type Action = {
    auth: (provider: Provider) => void
    logout: () => void
    reset: () => void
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

const logoutSigleflight = new Singleflight({
    url: `${process.env.BUN_PUBLIC_API_URL}/auth/logout`,
    method: "POST",
    withCredentials: true,
});

export const useAuth = create<State & Action>()(
    persist(
        (set, get) => ({
            authorized: false,
            accessToken: null,

            auth: (provider: Provider) => {
                if (provider === "oauth_google") {
                    window.location.href = `${process.env.BUN_PUBLIC_API_URL}/auth/google`
                }
            },

            logout: async () => {
                await logoutSigleflight.request();
                get().reset();
            },

            reset: () => {
                set(() => ({ authorized: false, accessToken: null }));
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