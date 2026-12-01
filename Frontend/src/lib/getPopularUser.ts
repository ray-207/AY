import { apiFetch } from "../api/apiFetch";
import type { UserProfile } from "../types/userProfile";
import { getCookie } from "./Cookie";

interface RawUserProfile{
    userId: string;
    firstName: string;
    lastName: string;
    username: string;
    followerCount: string;
    followingCount: string;
    isFollowing: boolean;
}

export function toUserProfile(u: RawUserProfile): UserProfile{
    return{
        ...u,
        userId: Number(u.userId),
        followerCount: Number(u.followerCount),
        followingCount: Number(u.followingCount),
    };
}

export async function getPopularUsers(limit: number = 8): Promise<UserProfile[]>{
    const currentUsername = getCookie<{ username: string }>("userData")?.username;

    const response = await apiFetch(
        `/api/otherusers/popular?limit=${limit + 1}`, {method: "GET"}
    );
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get popular users");
    }
    const data: {users:RawUserProfile[]} = await response.json();
    return data.users
        .filter(u => u.username !== currentUsername)
        .slice(0, limit)
        .map(toUserProfile);
}