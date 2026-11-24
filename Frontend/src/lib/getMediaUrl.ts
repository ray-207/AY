const SUPABASE_PUBLIC_URL = "https://mnoggwfptufohsvitxvr.supabase.co/storage/v1/object/public/thread-media";

export function getMediaUrl(storagePath: string): string {
    const encodedPath = storagePath
        .split("/")
        .map(segment => encodeURIComponent(segment))
        .join("/");

    return `${SUPABASE_PUBLIC_URL}/${encodedPath}`;
}