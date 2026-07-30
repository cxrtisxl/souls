import { useUser } from "@/entities";
import { useAuth } from "@/states/auth";
import { create } from "zustand";

export type LoginFlow = {
    active: boolean
}

export type LoginFlowActions = {
    run(): Promise<void>
}

export const useLoginFlow = create<LoginFlow & LoginFlowActions>((set) => ({
    active: true,

    run: async () => {
        set(() => ({ active: true }));

        var authState = useAuth.getState();

        // Auth state might persist, and we can't retrieve refresh cookie
        // so when the user is not authorized, we try to refresh.
        if (!authState.authorized) {
            console.log("trying auth")
            // Getting a new Access Token
            await authState.refresh();
        }

        authState = useAuth.getState();
        const userState = useUser.getState();

        // If not authed, just skip getting user
        if (authState.authorized) {
            console.log("getting user")
            // Requesting user data
            await userState.get();
        } else {
            await userState.reset();
        }

        set(() => ({ active: false }));
    }
}))
