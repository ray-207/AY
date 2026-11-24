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

    let currMode = $state<"lightMode" | "darkMode">("darkMode");
    let forYouPage = $state(true);

    let threads = $state<ThreadMedia[]>([])

    let nextOffset = $state(0);
    let loading = $state(false);
    let loadMoreSentinel: HTMLDivElement;
    let observer: IntersectionObserver;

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
        }catch(err){
            console.error(err);
        }finally{
            loading = false;
        }
    }

    onMount(() => {
        fetchThreads();
        observer = new IntersectionObserver(
            (entries) => {
                if (entries[0].isIntersecting) {
                    fetchThreads();
                }
            },
            {
                root: null,
                rootMargin: "300px",
                threshold: 0
            }
        );
        observer.observe(loadMoreSentinel);
        return () => {
            observer.disconnect();
        };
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
                        <p class = "threadMessage">{thread.threadMessageContent}</p>
                        {#each thread.mediaLinks as media}
                            {#if media.threadType === 1}
                                <img class = "threadContent" src={getMediaUrl(media.threadDataLink)} alt={media.mediaLinkMessage}/>
                            {:else if media.threadType === 2}
                                <video controls>
                                    <source class = "threadContent" src={getMediaUrl(media.threadDataLink)} type="video/mp4"/>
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
