import { Component, ChangeDetectionStrategy } from "@angular/core";
import { CommonModule } from "@angular/common";

@Component({
  selector: "app-log-in-page",
  standalone: true,
  imports: [CommonModule],
  templateUrl: "./log-in-page.component.html",
  styleUrl: "./log-in-page.component.scss",
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class LogInPageComponent {}
