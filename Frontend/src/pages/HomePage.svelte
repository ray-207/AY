<script lang="ts">
    import "../styles/homePage.css"
    import LeftSidebar from "../lib/LeftSidebar.svelte";
    import RightSidebar from "../lib/RightSidebar.svelte";
    import LightColors from "../styles/lightColors/HomePage.css?url"
    import DarkColors from "../styles/darkColors/HomePage.css?url"
    import DefaultProfile from "../assets/defaultUserProfile.png"

    import { apiFetch } from "../api/apiFetch";
    import { onMount } from "svelte";
    import type { ThreadMedia, SeeThreadResponse } from "../types/thread";
    import { getMediaUrl } from "../lib/getMediaUrl";
    import { getUserInformation } from "../lib/getUserInformation";
    import type { userInformation } from "../lib/getUserInformation";

    let currMode = $state<"lightMode" | "darkMode">("darkMode");
    let forYouPage = $state(true);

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

</script>

<svelte:head>
    <link rel="stylesheet" href={currMode === "darkMode" ? DarkColors : LightColors}>
</svelte:head>

{#if forYouPage}
    <style>
        #forYouBtn{
            font-weight: 600;
        }
    </style>
    <section class = "mainHomePage">
        <LeftSidebar currMode = {currMode}/>
        <section class = "mainPage">
            <div class = "forYouAndFollowing">
                <button class = "forYouAndFollowingBtn" id = "forYouBtn">For You</button>
                <button class = "forYouAndFollowingBtn" id = "followingBtn">Following</button>
            </div>

            <div class = "postNewThread">
                <div class = "inputAndProfile">
                    <img class = "postUserProfile" src={DefaultProfile} alt="userProfile">
                    <textarea class = "postNewThreadInput" placeholder="What's Happening?"></textarea>
                </div>
                <button class = "postNewThreadButton">Post</button>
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
                    </div>
                {/each}
                
                <div bind:this={loadMoreSentinel}></div>
                <span class = "loadingMoreThread">Loading...</span>
            </section>
        </section>
        <RightSidebar currMode = {currMode}/>

    </section>
{:else if !forYouPage}
    <section></section>    
{/if}