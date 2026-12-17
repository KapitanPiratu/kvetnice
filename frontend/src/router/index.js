import { createRouter, createWebHistory } from "vue-router";
import PublicLayout from "../../layouts/PublicLayout.vue";
import HomeView from "../../views/HomeView.vue";
import ClubhouseView from "../../views/ClubhouseView.vue";
import UnitDetailView from "../../views/UnitDetailView.vue";
import AdminLayout from "../../layouts/AdminLayout.vue";

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        {
            path: "/",
            component: PublicLayout,
            children: [
                { path: "", name: "home", component: HomeView },
                {
                    path: "clubhouse",
                    name: "clubhouse",
                    component: ClubhouseView,
                },
                {
                    path: ":slug",
                    name: "unit-detail",
                    component: UnitDetailView,
                },
            ],
        },
        {
            path: "/admin",
            component: AdminLayout,
        },
    ],
});

export default router;
