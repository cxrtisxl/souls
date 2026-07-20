import { createBrowserRouter } from "react-router";
import { logout as authLogout } from "./services/auth";
import { useEffect, useState } from "react";

import { Main } from "./views/Main";
import { Login } from "./views/Login";
import { useAuth } from "./store/auth";
import { Account } from "./views/Account";

export const router = createBrowserRouter([
    {
        path: "/",
        element: <Main />,
    },
    {
        path: "/login",
        element: <Login />,
    },
    {
        path: "/logout",
        element: <Logout />,
    },
    {
        path: "/refresh",
        element: <Dbg />,
    },
    {
        path: "/account",
        element: <Account />,
    },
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

export function Dbg() {
    const authRefresh = useAuth((state) => state.refresh);
    const token = useAuth((state) => state.accessToken);

    useEffect(() => {
        async function getToken() {
            await authRefresh();
        };
        getToken();
    }, []);

    return <div>{token}</div>
}