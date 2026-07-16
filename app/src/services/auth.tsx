export async function logout(): Promise<any> {
    const response = await fetch(`${process.env.BUN_PUBLIC_API_URL}/auth/logout`, {
        credentials: "include",
        method: "POST",
    });
    return await response.status;
}