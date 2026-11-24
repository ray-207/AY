import { apiFetch } from "../api/apiFetch"

export interface userInformation{
    firstName:string;
    lastName: string;
    username: string;
    email: string;
}

export async function getUserInformation(userId: number): Promise<userInformation>{
    const response = await apiFetch(
        "/api/users/getuserinformation",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                userId: userId
            })
        }
    )
    
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "something wrong");
    }

    const information: userInformation = await response.json();

    return information;
}