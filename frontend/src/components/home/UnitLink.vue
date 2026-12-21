<script setup>
import { ref, defineProps, onMounted } from "vue";

const props = defineProps(["unit"]);

const unit = ref({});
onMounted(() => {
    unit.value = props.unit;
    console.log(props.unit);
});
</script>

<template>
    <a :href="'/' + unit.url_slug">
        <div class="unit-link">
            <h3>{{ unit.name }}</h3>
        </div>
    </a>
</template>

<style scoped>
.unit-link {
    width: 40vw;
    height: 20vh;
    background-color: #ddd;
    border-radius: 8px;
    display: flex;
    justify-content: center;
    align-items: center;
}

.unit-link:hover {
    background-color: #ccc;
}

a {
    color: #000;
    text-decoration: none;
    width: auto;
    height: auto;
}
</style>
