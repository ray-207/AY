<script lang="ts">
    import "../styles/homePage.css" 
    import ExplorePage from "./ExplorePage.svelte";
    import LeftSidebar from "../lib/LeftSidebar.svelte";
    import RightSidebar from "../lib/RightSidebar.svelte";
    import LightColors from "../styles/lightColors/HomePage.css?url"
    import DarkColors from "../styles/darkColors/HomePage.css?url"
    import DefaultProfile from "../assets/defaultUserProfile.png"
    
    import { getLikeCount, isThreadLiked, setThreadLike } from "../lib/getLikes";
    import { getCommentAmount } from "../lib/getCommentAmount";
    import { apiFetch } from "../api/apiFetch";
    import { onMount } from "svelte";
    import type { ThreadMedia, SeeThreadResponse } from "../types/thread";
    import { getMediaUrl } from "../lib/getMediaUrl";
    import { getUserInformation } from "../lib/getUserInformation";
    import type { userInformation } from "../lib/getUserInformation";
    import { uploadFile } from "../lib/uploadFile";

    let currMode = $state<"lightMode" | "darkMode">("darkMode");
    let forYouPage = $state(true);
    let currentRoute = $state(window.location.hash.slice(1) || "/");

    onMount(() => {
        const handleRouteChange = () => {
            currentRoute = window.location.hash.slice(1) || "/";
        };
        window.addEventListener("hashchange", handleRouteChange);
        return () => window.removeEventListener("hashchange", handleRouteChange);
    });

    let threads = $state<ThreadMedia[]>([])
    let userMap = $state<Record<number, userInformation>>({});

    let nextOffset = $state(0);
    let loading = $state(false);
    let loadMoreSentinel = $state<HTMLDivElement>()
    let observer: IntersectionObserver;

    async function loadUserInformation(userIds: number[]){
        let missing = [...new Set(userIds)].filter(id => !userMap[id]);
        if(missing.length === 0) return;

        await Promise.all(missing.map(async (id) => {
            try{
                const info = await getUserInformation(id);
                userMap[id] = info;
            }catch(err){
                console.error(err);
                return;
            }
        }));
    }

    async function fetchThreads() {
        if(loading){
            return;
        }

        loading = true;
        try{
            const response = await apiFetch(
                "/api/thread/seethread",
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: JSON.stringify({
                        offset: String(nextOffset)
                    })
                }
            );

            if(!response.ok){
                console.error(response.status);
                return;
            }

            const data: SeeThreadResponse = await response.json();
            threads =  [...threads, ...data.feeds];
            nextOffset = Number(data.nextOffset);

            loadLikeCounts(data.feeds.map(t => t.threadId));
            loadCommentCounts(data.feeds.map(t => t.threadId));
            loadLikeStatus(data.feeds.map(t => t.threadId));
            await loadUserInformation(data.feeds.map(t => Number(t.threadUserId)));
        }catch(err){
            console.error(err);
        }finally{
            loading = false;
        }
    }

    onMount(() => {
        fetchThreads();
    });

    $effect(() => {
        if(!loadMoreSentinel){
            return;
        }
        observer = new IntersectionObserver(
            (entries) => {
                if(entries[0].isIntersecting) fetchThreads(); },
                { root: null, rootMargin: "300px", threshold: 0 }
        );
        observer.observe(loadMoreSentinel);
        return () => observer.disconnect();
    });

    function timeAgo(createdAtUnix: string){
        const seconds = Math.max(0, Math.floor(Date.now() / 1000) - Number(createdAtUnix));
        if(seconds < 60) return `${seconds}s`;
        const minutes = Math.floor(seconds / 60);
        if(minutes < 60) return `${minutes}m`;
        const hours = Math.floor(minutes / 60);
        if(hours < 24) return `${hours}h`;
        const days = Math.floor(hours / 24);
        if(days < 30) return `${days}d`;
        const months = Math.floor(days / 30);
        if(months < 12) return `${months}mo`;
        return `${Math.floor(months / 12)}y`;
    }

    let likedThreads = $state<Record<string, boolean>>({});
    let likeCounts = $state<Record<string, number>>({});
    let commentCounts = $state<Record<string, number>>({});

    async function loadCommentCounts(threadIds: string[]){
        try{
            const counts = await getCommentAmount(threadIds.map(Number));
            for(const id of threadIds){
                commentCounts[id] = counts[Number(id)] ?? 0;
            }
        }catch(err){
            console.error(err);
        }
    }

    async function loadLikeCounts(threadIds: string[]){
        try{
            const counts = await getLikeCount(threadIds.map(Number));
            for(const id of threadIds){
                likeCounts[id] = counts[Number(id)] ?? 0;
            }
        }catch(err){
            console.error(err);
        }
    }

    async function loadLikeStatus(threadIds: string[]){
        await Promise.all(threadIds.map(async (id) => {
            try{
                likedThreads[id] = await isThreadLiked(Number(id));
            }catch(err){
                console.error(err);
            }
        }));
    }

    async function toggleLike(threadId: string){
        const like = !likedThreads[threadId];
        likedThreads[threadId] = like;
        likeCounts[threadId] = Math.max(0, (likeCounts[threadId] ?? 0) + (like ? 1 : -1));
        try{
            await setThreadLike(Number(threadId), like);
        }catch(err){
            console.error(err);
        }
    }

    let activeButtons = $state<Record<string, boolean>>({});

    function toggleButton(key: string){
        activeButtons[key] = !activeButtons[key];
    }

    let messagePosted = $state("");
    let selectedFiles = $state<File[]>([]);
    let uploadError = $state("");
    let postThread = $state(false);

    const allowedTypes: Record<string, number> = {
        "image/jpeg": 1,
        "image/png": 1,
        "image/webp": 1,
        "image/gif": 1,
        "video/mp4": 2,
        "video/webm": 2,
        "video/quicktime": 2
    };
    const MAX_UPLOAD_FILE_SIZE = 50 * 1024 * 1024;
    const MAX_FILES = 5;

    function handleFileSelection(event:Event){
        const target = event.target as HTMLInputElement;

        if(!target.files)return;
        uploadError = "";

        const files = Array.from(target.files);

        if(files.length + selectedFiles.length > MAX_FILES){
            uploadError = `you cannot upload more than ${MAX_FILES} files!`
            target.value = "";
            return;
        }

        for(const file of files){
            if (!(file.type in allowedTypes)) {
                uploadError = "Unsupported File Type!";
                target.value = "";
                return;
            }

            const extention = file.name.split(".").pop()?.toLocaleLowerCase();
            const allowedExtensions: Record<string, string[]> = {
                "image/jpeg": ["jpg", "jpeg"],
                "image/png": ["png"],
                "image/webp": ["webp"],
                "image/gif": ["gif"],
                "video/mp4": ["mp4"],
                "video/webm": ["webm"],
                "video/quicktime": ["mov"]
            };

            if(!extention || !allowedExtensions[file.type]?.includes(extention)){
                uploadError = "unsupported file extention!";
                target.value = "";
                return;
            }
            if(file.size > MAX_UPLOAD_FILE_SIZE){
                uploadError = "File too big (max 50MB)!";
                target.value = "";
                return;
            } 
        }

        selectedFiles    = [...selectedFiles, ...files];
        target.value = "";
    }

    async function handlePostThread(){
        if(postThread) return;

        const message = messagePosted.trim();
        if(message === "" && selectedFiles.length === 0){
            uploadError = "thread cannot be empty!";
            return;
        }

        postThread = true;
        uploadError = "";
        try{
            const storagePaths = await Promise.all(selectedFiles.map(file => uploadFile(file)));

            const mediaLinks = selectedFiles.map((file, i) => ({
                threadDataLink: storagePaths[i],
                threadType: allowedTypes[file.type],
                displayOrder: i,
                mediaLinkMessage: ""
            }));

            const response = await apiFetch(
                "/api/thread/createthread",
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    body: JSON.stringify({
                        threadMessage: message,
                        mediaLinks: mediaLinks
                    })
                }
            );

            if(!response.ok){
                const errorMessage = (await response.text()).trim();
                throw new Error(errorMessage || "failed to post thread");
            }
            messagePosted = "";
            selectedFiles = [];
            alert("Upload successful");

            threads = [];
            nextOffset = 0;
            await fetchThreads();
        }catch(err){
            console.error(err);
            uploadError = err instanceof Error ? err.message : "failed to post thread";
            alert(`Upload failed: ${uploadError}`);
        }finally{
            postThread = false;
        }
    }
</script>

<svelte:head>
    <link rel="stylesheet" href={currMode === "darkMode" ? DarkColors : LightColors}>
</svelte:head>

<section class = "mainHomePage">
    <LeftSidebar currMode = {currMode}/>
    {#if currentRoute === "/explore"}
        <ExplorePage/>
    {:else if forYouPage}
        <style>
            #forYouBtn{
                font-weight: 600;
            }
        </style>
        <section class = "mainPage">
            <div class = "forYouAndFollowing">
                <button class = "forYouAndFollowingBtn" id = "forYouBtn">For You</button>
                <button class = "forYouAndFollowingBtn" id = "followingBtn">Following</button>
            </div>

            <div class = "postNewThread">
                <div class = "inputAndProfile">
                    <img class = "postUserProfile" src={DefaultProfile} alt="userProfile">
                    <textarea class = "postNewThreadInput" placeholder="What's Happening?" bind:value={messagePosted}></textarea>
                </div>
                <div class = "postAndUploadFile">
                    <input type="file" class="chooseFile" multiple accept={Object.keys(allowedTypes).join(",")} onchange={handleFileSelection}>
                    <span class = "selectedFileNames" title={selectedFiles.map(f => f.name).join(", ")}>{selectedFiles.map(f => f.name).join(", ")}</span>
                    <button class = "postNewThreadButton" onclick={handlePostThread}>Post</button>
                </div>
            </div>

            <section class = "threadPage">
                {#each threads as thread}
                    <div class = "thread">
                        <div class = "threadPoster">
                            <img src={DefaultProfile} alt="posterProfile" class = "posterProfile">
                            <div class = "posterUsernameAndEmail">
                                <span class = "posterFirstName">{userMap[Number(thread.threadUserId)]?.firstName ?? "Loading..."}</span>
                                <span class = "posterUsername">{userMap[Number(thread.threadUserId)]? "@" + userMap[Number(thread.threadUserId)].username : "Loading..."}</span>
                                
                            </div>
                            <span class = "threadUploadDate">{timeAgo(thread.createdAtUnix)}</span>
                        </div>
                        <p class = "threadMessage">{thread.threadMessageContent}</p>
                        {#each thread.mediaLinks as media}
                            {#if media.threadType === 1}
                                <img class = "threadContent" src={getMediaUrl(media.threadDataLink)} alt={media.mediaLinkMessage}/>
                            {:else if media.threadType === 2}
                                <video class = "threadContent" controls>
                                    <source src={getMediaUrl(media.threadDataLink)} type="video/mp4"/>
                                </video>
                            {/if}
                        {/each}
                        <div class = "buttonsContainer">
                            <button class = "communityNotes buttonUnderThread" class:activeButton={activeButtons[thread.threadId + "-comment"]} onclick={() => toggleButton(thread.threadId + "-comment")}>&#x1F5E8;</button>
                            <span class = "commentCount">{commentCounts[thread.threadId] ?? 0}</span>
                            <button class = "likeSymbol buttonUnderThread" style:color={likedThreads[thread.threadId] ? "rgb(24, 149, 222)" : "whitesmoke"} onclick={() => toggleLike(thread.threadId)}>&#9825;</button>
                            <span class = "likeCount">{likeCounts[thread.threadId] ?? 0}</span>
                            <button class = "repostSymbol buttonUnderThread" class:activeButton={activeButtons[thread.threadId + "-repost"]} onclick={() => toggleButton(thread.threadId + "-repost")}>&#8644;</button>
                            <button class = "saveSymbol buttonUnderThread" class:activeButton={activeButtons[thread.threadId + "-save"]} onclick={() => toggleButton(thread.threadId + "-save")}>&#9929;</button>
                        </div>
                    </div>
                {/each}
                
                <div bind:this={loadMoreSentinel}></div>
                <span class = "loadingMoreThread">Loading...</span>
            </section>
        </section>
    {/if}
    <RightSidebar currMode = {currMode}/>
</section>