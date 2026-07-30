import { Singleflight } from "@/helpers/singleflight";
import { useAuth } from "@/states/auth";
import axios from "axios";

// TODO add retries
export const apiPublic = axios.create({
    baseURL: process.env.BUN_PUBLIC_API_URL,
    timeout: 5000,
});

export const api = axios.create({
    baseURL: process.env.BUN_PUBLIC_API_URL,
    timeout: 5000,
});

declare module "axios" {
    export interface InternalAxiosRequestConfig {
        _retryCount?: number;
        _authRetried?: boolean;
    }
}

const refreshSigleflight = new Singleflight({
    url: `${process.env.BUN_PUBLIC_API_URL}/auth/refresh`,
    method: "POST",
    withCredentials: true,
});

const MAX_RETRIES = 3;
class AuthFailedError extends Error { }

api.interceptors.request.use(
    async (config) => {
        console.log("sending", config)
        let accessToken = useAuth.getState().accessToken;
        if (!accessToken) {
            let token: string | null = null;
            try {
                const resp = await refreshSigleflight.request();
                token = resp?.data?.["access_token"] ?? null;
            } catch (e) {
                if (!axios.isAxiosError(e)) throw e;

                if (e.response?.status === 401) {
                    useAuth.getState().reset();
                    config._authRetried = true;
                }
                throw new axios.AxiosError(
                    e.message,
                    e.code,
                    config, // - maintaining flags and context
                    e.request,
                    e.response, // - status from refresh request
                );
            }
            if (!token) {
                useAuth.getState().reset();
                throw new AuthFailedError("refresh failed");
            }
            useAuth.setState({ authorized: true, accessToken: token });
            accessToken = token;
        }
        config.headers.set("Authorization", `Bearer ${accessToken}`);
        return config;
    },
    (error: any) => Promise.reject(error)
);

api.interceptors.response.use(
    (response: any) => response,
    async (error: unknown) => {
        if (!axios.isAxiosError(error)) {
            return Promise.reject(error);
        }
        const config = error.config;
        if (!config) {
            return Promise.reject(error);
        }
        const response = error.response;
        if (!response || (response.status >= 500 && response.status < 600)) {
            config._retryCount = config._retryCount ?? 0;
            if (config._retryCount >= MAX_RETRIES) {
                return Promise.reject(error);
            }
            config._retryCount += 1;
            return api(config);
        }
        if (response.status === 401) {
            if (config._authRetried) return Promise.reject(error);
            config._authRetried = true;
            useAuth.setState({ accessToken: null });
            return api(config);
        }
        return Promise.reject(error);
    }
);
