<script lang="ts">
    import "../styles/rightSidebar.css"
    import LightColors from "../styles/lightColors/RightSidebar.css?url";
    import DarkColors from "../styles/darkColors/RightSidebar.css?url";
    import DefaultProfile from "../assets/defaultUserProfile.png"

    let { currMode }: {
        currMode: "darkMode" | "lightMode";
    } = $props();
</script>

<svelte:head>
    <link rel="stylesheet" href={currMode === "lightMode" ? LightColors : DarkColors}>
</svelte:head>

<section class = "RightSidebar">
    <input type="text" placeholder="Search" class="searchInput">

    <div class = "subsscribeContainer">
        <h3 class ="subscribeTitle">Subscribe to Premium</h3>
        <span class = "subscribeSubtitle">Subscribe to unlock new features and if eligible, recieve a share of revenue.</span>
        <button class = "subscribeButton">Subscribe</button>
    </div>

    <div class = "trendingTopicContainer">
        <h3 class = "trendingTopicTitle">What's Happening</h3>

        <div class = "mostTrendingMusicContainer">
            <img src={DefaultProfile} alt="userProfile" class = "TrendingUserProfile">

            <div class = "mostTrendingMusicTitleAndCategory">
                <h4 class = "mostTrendingMusicTitle">Loading...</h4>
                <span class = "mostTrendingMusicCategory">Loading...</span>
            </div>
        </div>

        <div class = "trendingTopics">
            <div class = "trendingContainer">
                <span class = "trendingTopicCategory">Loading...</span>
                <h4 class = "trendingTitle">Loading...</h4>
                <span class = "amountOfTags">Loading...</span>
            </div>

            <button class = "exploreButton">...</button>
        </div>

        <div class = "trendingTopics">
            <div class = "trendingContainer">
                <span class = "trendingTopicCategory">Loading...</span>
                <h4 class = "trendingTitle">Loading...</h4>
                <span class = "amountOfTags">Loading...</span>
            </div>

            <button class = "exploreButton">...</button>
        </div>

        <div class = "trendingTopics">
            <div class = "trendingContainer">
                <span class = "trendingTopicCategory">Loading...</span>
                <h4 class = "trendingTitle">Loading...</h4>
                <span class = "amountOfTags">Loading...</span>
            </div>

            <button class = "exploreButton">...</button>
        </div>

        <div class = "trendingTopics">
            <div class = "trendingContainer">
                <span class = "trendingTopicCategory">Loading...</span>
                <h4 class = "trendingTitle">Loading...</h4>
                <span class = "amountOfTags">Loading...</span>
            </div>

            <button class = "exploreButton">...</button>
        </div>

        <button class = "showMoreBtn">show more</button>
    </div>

    <div class = "whoToFollowContainer">
        <h3 class = "whoToFollowTitle">Who To Follow</h3>

        <div class = "whoToFollow">
            <img src={DefaultProfile} alt="userProfile" class = "followUserProfile">

            <div class = "peopleUsernameAndEmail">
                <h4 class = "peopleUsername">Loading...</h4>
                <span class = "peopleEmail">Loading...</span>
            </div>

            <button class = "followBtn">Follow</button>
        </div>

        <div class = "whoToFollow">
            <img src={DefaultProfile} alt="userProfile" class = "followUserProfile">

            <div class = "peopleUsernameAndEmail">
                <h4 class = "peopleUsername">Loading...</h4>
                <span class = "peopleEmail">Loading...</span>
            </div>

            <button class = "followBtn">Follow</button>
        </div>

        <div class = "whoToFollow">
            <img src={DefaultProfile} alt="userProfile" class = "followUserProfile">

            <div class = "peopleUsernameAndEmail">
                <h4 class = "peopleUsername">Loading...</h4>
                <span class = "peopleEmail">Loading...</span>
            </div>

            <button class = "followBtn">Follow</button>
        </div>

        <button class = "showMoreBtn">show more</button>
    </div>
</section>