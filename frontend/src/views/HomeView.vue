<script setup>
import HeroSection from "@/components/home/HeroSection.vue";
import UnitsSection from "@/components/home/UnitsSection.vue";
import AboutSection from "@/components/home/AboutSection.vue";
import ContactSection from "@/components/home/ContactSection.vue";
import ClubhouseSection from "@/components/home/ClubhouseSection.vue";
import SponsorsSection from "@/components/home/SponsorsSection.vue";
</script>

<template>
    <div class="sections">
        <HeroSection />
        <UnitsSection />
        <AboutSection />
        <ContactSection />
        <ClubhouseSection />
        <SponsorsSection />
    </div>
</template>

<style scoped>
.sections > div {
    width: 100vw;
    height: 100vh;
    position: relative;
}
</style>
