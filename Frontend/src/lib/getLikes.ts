import { apiFetch } from "../api/apiFetch"

export async function getLikeCount(threadId: number): Promise<number>{
    const response = await apiFetch(
        "/api/thread/like/count",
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
        throw new Error(errorMessage || "failed to get like count");
    }
    const data: { likeCount: string } = await response.json();
    return Number(data.likeCount);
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