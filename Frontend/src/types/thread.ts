export interface MediaLink {
    threadDataLink: string;
    threadType: number;
    displayOrder: number;
    mediaLinkMessage: string;
}

export interface ThreadMedia {
    threadId: string;
    threadMessageContent: string;
    threadUserId: string;
    mediaLinks: MediaLink[];
    createdAtUnix: string;
}

export interface SeeThreadResponse {
    feeds: ThreadMedia[];
    nextOffset: string;
    totalThreads: string;
}