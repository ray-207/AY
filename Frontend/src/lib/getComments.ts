import { apiFetch } from "../api/apiFetch"

export interface threadComment{
    comment: string;
    commentedAt: number;
}
interface getCommentsResponse{
    comments: {
        commentId: string;
        userId: string;
        commentMessage: string;
        createdAtUnix: string;
    }[];
    nextAfterCommentId: string;
    totalComments: string;
}
export async function getComments(threadId: number, afterCommentId: number = 0): Promise<threadComment[]>{
    const response = await apiFetch(
        "/api/thread/comment/list",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                threadId: threadId,
                afterCommentId: afterCommentId
            })
        }
    )
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get comments");
    }

    const data: getCommentsResponse = await response.json();

    return data.comments.map(c => ({
        comment: c.commentMessage,
        commentedAt: Number(c.createdAtUnix)
    }));
}