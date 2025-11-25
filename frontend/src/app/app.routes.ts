import { Routes } from "@angular/router";
import { LandingComponent } from "./components/landing/landing.component";
import { AboutComponent } from "./components/about/about.component";
import { ProfileComponent } from "./components/profile/profile.component";
import { LearnComponent } from "./components/learn/learn.component";
import { LogInPageComponent } from "./components/log-in-page/log-in-page.component";
import { SignUpPageComponent } from "./components/sign-up-page/sign-up-page.component";

export const routes: Routes = [
  {
    path: "",
    component: LandingComponent,
  },
  {
    path: "about",
    component: AboutComponent,
  },
  {
    path: "profile",
    component: ProfileComponent,
  },
  {
    path: "learn",
    component: LearnComponent,
  },
  {
    path: "log-in-page",
    component: LogInPageComponent,
  },
  {
    path: "sign-up-page",
    component: SignUpPageComponent,
  },
];
