import type { AxiosRequestConfig, AxiosResponse } from "axios";
import axios from "axios";

export class Singleflight {
    private inflight: Promise<AxiosResponse> | null = null;

    constructor(readonly config: AxiosRequestConfig) { }

    public request(): Promise<AxiosResponse> {
        if (this.inflight) {
            return this.inflight;
        }
        this.inflight = axios(this.config)
            .finally(() => {
                this.inflight = null;
            });
        return this.inflight;
    }
}
