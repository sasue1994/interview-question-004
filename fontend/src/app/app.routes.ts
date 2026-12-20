import { Routes } from '@angular/router';
import { RegisterFrom } from './pages/register-from/register-from';

export const routes: Routes = [

    {path: "home",component:RegisterFrom},
    { path: '', redirectTo: 'home', pathMatch: 'full' }
];
