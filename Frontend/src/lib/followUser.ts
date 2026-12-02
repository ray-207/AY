import { apiFetch } from "../api/apiFetch";

export async function followUser(followedUserId: number): Promise<{ following: boolean; followerCount: number }>{
    const response = await apiFetch(`/api/otherusers/follow`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ followedUserId }),
    });
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to follow user");
    }
    const data: { following?: boolean; followerCount?: string } = await response.json();
    return {
        following: data.following ?? false,
        followerCount: Number(data.followerCount ?? 0),
    };
}

export async function unfollowUser(unfollowedUserId: number): Promise<{ following: boolean; followerCount: number }>{
    const response = await apiFetch(`/api/otherusers/unfollow`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ unfollowedUserId }),
    });
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to unfollow user");
    }
    const data: { following?: boolean; followerCount?: string } = await response.json();
    return {
        following: data.following ?? false,
        followerCount: Number(data.followerCount ?? 0),
    };
}