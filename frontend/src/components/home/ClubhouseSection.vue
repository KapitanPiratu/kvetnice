<script setup></script>

<template>
    <div>
        <h1>Skautský dům</h1>
        <div class="clubhouse-info">
            <p>
                Základní popis klubovny <br />
                <br />
                Lorem ipsum dolor sit, amet consectetur adipisicing elit.
                Explicabo assumenda sequi, eius id quam accusantium, eligendi
                accusamus recusandae velit hic, necessitatibus sunt modi
                voluptate pariatur perferendis nisi odio veritatis voluptates?
            </p>
            <a href="/clubhouse">
                <div class="reservation-link">
                    <h3>Rezervace klubovny</h3>
                </div>
            </a>
        </div>
    </div>
</template>

<style scoped>
.clubhouse-info {
    position: absolute;
    top: 40vh;
    left: 50vw;
    transform: translate(-50%, -50%);

    width: 90vw;
    height: 60vh;
}

p {
    background-color: #ddd;
    border-radius: 8px;
    padding: 1vw;
}

.reservation-link {
    width: 20vw;
    height: 10vh;
    background-color: #ccc;
    border-radius: 8px;
    display: flex;
    justify-content: center;
    align-items: center;
    margin-top: 5vh;
}

.reservation-link:hover {
    background-color: #bbb;
    cursor: pointer;
}

a {
    color: #000;
    text-decoration: none;
    width: auto;
    height: auto;
}
</style>
