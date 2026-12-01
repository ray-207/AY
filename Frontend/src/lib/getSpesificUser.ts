import { apiFetch } from "../api/apiFetch";
import type { UserProfileResult } from "../types/userProfile";
import { toUserProfile } from "./getPopularUser";

export async function getSpecificUser(userId: number): Promise<UserProfileResult> {
    const response = await apiFetch(`/api/otherusers/profile/${userId}`, { method: "GET" });

    if (response.status === 404 || response.status === 400) {
        return [false, null];
    }
    if (!response.ok) {
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get user profile");
    }
    const data: { user: Parameters<typeof toUserProfile>[0] } = await response.json();
    return [true, toUserProfile(data.user)];
}