export function storeCookie(name: string, value : unknown, maxAge : number = 5 * 24 * 60 * 60){
    const cookieValue = encodeURIComponent(JSON.stringify(value));
    const secure = location.protocol === "https:" ? "; Secure" : "";

    document.cookie = `${encodeURIComponent(name)}=${cookieValue}; Path =/; Max-Age=${maxAge}; SameSite=Lax${secure}`;
}
export function getCookie<T>(name : string): T | null {
    const cookies = document.cookie.split("; ");
    const targetCookie = cookies.find(
        cookie => cookie.startsWith(`${encodeURIComponent(name)}=`)
    );

    if(!targetCookie){
        return null
    }

    try{
        const value = targetCookie.substring(encodeURIComponent(name).length + 1);

        return JSON.parse(decodeURIComponent(value)) as T;
    }catch{
        return null;
    }

    return null;
}
export function deleteCookie(name : string){
    document.cookie = `${encodeURIComponent(name)}=; Path =/; Max-Age=0; SameSite=Lax`;
}