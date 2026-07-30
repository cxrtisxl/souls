import { api, apiPublic } from "./api";

export const getUser = async () => {
    const resp = await api.get("/user");
    console.log("USER", resp);
    return resp.data;
}

export const getAccount = async (authed: boolean) => {
    const client = authed ? api : apiPublic;
    const resp = await client.get("/account");
    return resp.data;
}

