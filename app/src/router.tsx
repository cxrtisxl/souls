import { createBrowserRouter } from "react-router";
import { logout as authLogout } from "./services/auth";
import { useEffect } from "react";

import {
    Main,
    Login,
    Account,
    Discover,
    Career,
    Date,
    Onboarding
} from "./presentation/pages";

export const router = createBrowserRouter([
    {
        // Main landing page
        path: "/",
        element: <Main />,
    },
    {
        // Login page
        path: "/login",
        element: <Login />,
    },
    {
        // Account Page
        path: "/account",
        element: <Account />,
    },
    {
        // Search and results
        path: "/discover",
        element: <Discover />,
    },
    {
        // Search and results
        path: "/career",
        element: <Career />,
    },
    {
        // Search and results
        path: "/date",
        element: <Date />,
    },
    {
        // Search and results
        path: "/onboarding",
        element: <Onboarding />,
    },
    // {
    //     // Debug only - remove
    //     path: "/logout",
    //     element: <Logout />,
    // },
]);

export function Logout() {
    useEffect(() => {
        async function logout() {
            console.log(await authLogout());
        };
        logout();
    }, []);

    return <div>Logout</div>
}