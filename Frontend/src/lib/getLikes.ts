import { apiFetch } from "../api/apiFetch"

export async function getLikeCount(threadIds: number[]): Promise<Record<number, number>>{
    const response = await apiFetch(
        "/api/thread/like/amount",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                threadIds: threadIds
            })
        }
    )
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get like count");
    }
    const data: { amounts: Record<string, string> } = await response.json();
    const counts: Record<number, number> = {};
    for(const id of threadIds){
        counts[id] = Number(data.amounts?.[id] ?? 0);
    }
    return counts;
}
export async function isThreadLiked(threadId: number): Promise<boolean>{
    const response = await apiFetch(
        "/api/thread/like/status",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                threadId: threadId
            })
        }
    )
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get like status");
    }

    const data: { liked: boolean } = await response.json();

    return data.liked;
}
export async function setThreadLike(threadId: number, like: boolean): Promise<void>{
    const response = await apiFetch(
        like ? "/api/thread/like" : "/api/thread/unlike",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                threadId: threadId
            })
        }
    )
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to update like");
    }
}