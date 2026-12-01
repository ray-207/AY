import { apiFetch } from "../api/apiFetch"
export async function getCommentAmount(threadIds: number[]): Promise<Record<number, number>>{
    const response = await apiFetch(
        "/api/thread/comment/amount",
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
        throw new Error(errorMessage || "failed to get comment amount");
    }
    const data: { amounts: Record<string, string> } = await response.json();
    const counts: Record<number, number> = {};
    for(const id of threadIds){
        counts[id] = Number(data.amounts?.[id] ?? 0);
    }
    return counts;
}
