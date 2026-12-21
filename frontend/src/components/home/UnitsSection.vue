<script setup>
import UnitLink from "./UnitLink.vue";
import { ref } from "vue";
const units = ref([]);

// TEST DATA - for testing purposes only!!!
// simulates fetching units
units.value = [
    {
        id: "62add846-9d27-4ed8-99a3-63bd62552058",
        name: "1. oddil",
        description_md: "# 1. oddil \nNeco malo o Robinsonech",
        url_slug: "robinsoni",
    },
    {
        id: "c5e363df-a7c3-42c7-bcdd-f219881dbebd",
        name: "2. oddil",
        description_md: "# 2. oddil \nNeco malo o Bobovcich",
        url_slug: "bobuv",
    },
    {
        id: "daaa4483-6e76-4be1-a8ff-39abbc465c9f",
        name: "4. oddil",
        description_md: "# 4. oddil \nNeco malo o Martancich",
        url_slug: "martanci",
    },
    {
        id: "c73b0637-39e2-47bf-b616-7e6aabfe4508",
        name: "7. oddil",
        description_md: "# 7. oddil \nNeco malo o Podhoracich",
        url_slug: "podhoraci",
    },
];
</script>

<template>
    <div>
        <h1>Oddíly</h1>
        <div class="links">
            <UnitLink v-for="unit in units" :unit="unit" />
        </div>
    </div>
</template>

<style scoped>
.links {
    position: absolute;
    top: 50vh;
    left: 50vw;
    transform: translate(-50%, -50%);

    width: 90vw;
    height: 60vh;
    display: grid;
    grid-template-columns: 1fr 1fr;
}
</style>
