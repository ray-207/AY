import { apiFetch } from "../api/apiFetch";
import type { UserSummary } from "../types/userProfile";

export async function getUsersBySubstring(substring: string): Promise<UserSummary[]> {
    const trimmed = substring.trim();
    if (trimmed === "") return [];   

    const response = await apiFetch(
        `/api/users/search?substring=${encodeURIComponent(trimmed)}`,
        { method: "GET" }
    );
    if (!response.ok) {
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to search users");
    }
    const data: { users: (Omit<UserSummary, "userId"> & { userId: string })[] } = await response.json();
    return data.users.map(u => ({ ...u, userId: Number(u.userId) }));
}