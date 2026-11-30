import { apiFetch } from "../api/apiFetch";

interface CreateMediaUploadUrlResponse {
    uploadUrl: string;
    storagePath: string;
}

export async function uploadFile(file: File): Promise<string>{
    const extention = file.name.split(".").pop()?.toLowerCase() ?? "";
    const response = await apiFetch(
        "/api/thread/media/upload-url",
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                mimeType: file.type,
                fileExtention: extention
            })
        }
    );
    if(!response.ok){
        const errorMessage = (await response.text()).trim();
        throw new Error(errorMessage || "failed to get upload url");
    }
    const data: CreateMediaUploadUrlResponse = await response.json();
    if(!data.uploadUrl || !data.storagePath){
        throw new Error("invalid upload url response");
    }

    const uploadResponse = await fetch(
        data.uploadUrl,
        {
            method: "PUT",
            headers: {
                "Content-Type": file.type
            },
            body: file
        }
    );

    if(!uploadResponse.ok){
        const errorMessage = (await uploadResponse.text()).trim();
        throw new Error(errorMessage || "failed to upload file");
    }

    return data.storagePath;
}