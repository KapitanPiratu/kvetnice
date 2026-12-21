<script setup>
import { ref } from "vue";
import { useRoute } from "vue-router";
const unit = ref([]);

const route = useRoute();

// TEST DATA - for testing purposes only!!!
// simulates fetching units
const units = [
    {
        id: "62add846-9d27-4ed8-99a3-63bd62552058",
        name: "1. oddil Robinsoni",
        description_md: "# 1. oddil \nNeco malo o Robinsonech",
        url_slug: "robinsoni",
    },
    {
        id: "c5e363df-a7c3-42c7-bcdd-f219881dbebd",
        name: "2. Bobuv oddil",
        description_md: "# 2. oddil \nNeco malo o Bobovcich",
        url_slug: "bobuv",
    },
    {
        id: "daaa4483-6e76-4be1-a8ff-39abbc465c9f",
        name: "4. oddil Martanci",
        description_md: "# 4. oddil \nNeco malo o Martancich",
        url_slug: "martanci",
    },
    {
        id: "c73b0637-39e2-47bf-b616-7e6aabfe4508",
        name: "7. oddil Podhoraci",
        description_md: "# 7. oddil \nNeco malo o Podhoracich",
        url_slug: "podhoraci",
    },
];

unit.value = units.find((el) => el.url_slug == route.params.slug);
</script>

<template>
    <h1>{{ unit.name }}</h1>
    <div class="description-text">
        <p>{{ unit.description_md }}</p>
        <br />
        <a href="/">Domů</a>
    </div>
</template>

<style scoped>
.description-text {
    position: absolute;
    top: 45vh;
    left: 50vw;
    transform: translate(-50%, -50%);
    background-color: #ddd;
    border-radius: 8px;
    padding: 1vw;

    width: 90vw;
    height: 60vh;
}
</style>
