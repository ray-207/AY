export interface UserProfile {
    userId: number;
    firstName: string;
    lastName: string;
    username: string;
    followerCount: number;
    followingCount: number;
    isFollowing: boolean;   
}

export type UserProfileResult = [true, UserProfile] | [false, null];

export interface UserSummary {
    userId: number;
    firstName: string;
    lastName: string;
    username: string;
}