import { Singleflight } from "@/helpers/singleflight";
import { useAuth } from "@/store/auth";
import axios from "axios";

declare module "axios" {
    export interface InternalAxiosRequestConfig {
        _retryCount?: number;
        _authRetried?: boolean;
    }
}

const MAX_RETRIES = 3;

const api = axios.create({
    baseURL: process.env.BUN_PUBLIC_API_URL,
    timeout: 5000,
});

const refreshSigleflight = new Singleflight({
    url: `${process.env.BUN_PUBLIC_API_URL}/refresh`,
    method: "POST",
    withCredentials: true,
});

api.interceptors.request.use(
    async (config) => {
        let token = useAuth.getState().accessToken;
        if (!token) {
            const resp = await refreshSigleflight.request();
            if (resp.status !== 200) {
                useAuth.setState({ authorized: false, accessToken: null })
                return Promise.reject(new Error(`${resp.status}`));
            }
            if (!resp.data['access_token']) {
                useAuth.setState({ authorized: false, accessToken: null })
                return Promise.reject(new Error(`${500}`));
            }
            useAuth.setState({ authorized: true, accessToken: resp.data['access_token'] })
            token = useAuth.getState().accessToken;
        }
        config.headers.set("Authorization", `Bearer ${token}`);
        return config;
    },
    (error) => Promise.reject(error)
);

api.interceptors.response.use(
    (response) => response,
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
