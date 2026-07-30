import { api } from "@/services/api"
import { create } from "zustand"

export type User = {
    id: string | null,
    email: string,
    created: string,
    error: Error | null,
}

export type UserActions = {
    get(): Promise<void>
    reset(): void
}

export const useUser = create<User & UserActions>((set, current) => ({
    id: null,
    email: "",
    created: "",
    error: null,


    get: async () => {
        try {
            const userRaw = await api.getUser()
            set(() => ({
                id: userRaw.id || null,
                email: userRaw.email || "",
                created: userRaw.created || "",
                error: null,
            }));
        } catch (e) {
            set(() => ({
                error: e as Error | null
            }));
        }
    },

    reset: () => {
        set(() => ({
            id: null,
            email: "",
            created: "",
            error: null,
        }));
    }
}))


