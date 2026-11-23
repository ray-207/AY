const BASE_URL = "http://localhost:8000";

let accessToken: string | null = null;
let refreshPromise: Promise<boolean> | null = null;

export function setAccessToken(token: string): void{
    accessToken = token;
}

export function getAccessToken(): string|null{
    return accessToken;
}

export function clearAccessToken(){
    accessToken = null;
}

async function refreshAccessToken(): Promise<boolean>{
    if(refreshPromise){
        return refreshPromise;
    }
    refreshPromise = (async () => {
        try{
            const response = await fetch(
                `${BASE_URL}/api/users/refresh`,
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: "{}",
                    credentials: "include"
                }
            );

            if(!response.ok){
                accessToken = null;
                return false;
            }

            const data = await response.json();
            if(!data.token){
                accessToken = null;
                return false;
            }
            accessToken = data.token;

            return true;
        }catch(err){
            console.error(err);
            accessToken = null;
            return false;
        }finally{

        }
    })();

    try{
        return await refreshPromise;
    }catch(err){
        console.log(err);
    }finally{
        refreshPromise = null;
    }
    return false;
}

export async function apiFetch(endpoint: string, options: RequestInit = {}): Promise<Response>{
    const url = `${BASE_URL}${endpoint}`;

    const headers = new Headers(options.headers);
    if(accessToken){
        headers.set(
            "Authorization",
            `Bearer ${accessToken}`
        );
    }
    //try to fetch first, refresh if expires
    const response = await fetch(
        url, {...options, headers, credentials: "include"}
    );

    const publicEndpoints = [
        "/api/users/login",
        "/api/users/register",
        "/api/users/refresh"
    ];

    if(publicEndpoints.includes(endpoint)){
        return response;
    }

    if(response.status !== 401){
        return response;
    }

    const refreshed = await refreshAccessToken();
    if(!refreshed){
        return response;
    }

    const retryHeaders = new Headers(options.headers);
    retryHeaders.set(
        "Authorization",
        `Bearer ${accessToken}`
    );

    const retryResponse = await fetch(
        url, {
            ...options, headers:retryHeaders, credentials: "include"     
        }
    );

    return retryResponse;
}