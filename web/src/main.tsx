import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { createBrowserRouter, RouterProvider } from 'react-router'
import NotFound from './pages/not-found.tsx'
import AdminHome from './pages/AdminHome.tsx'

const router = createBrowserRouter([
    {
        path: "/",
        element: <AdminHome />
    },
    {
        path: "*",
        element: <NotFound />
    }
])

createRoot(document.getElementById('root')!).render(
    <StrictMode>
        <RouterProvider router={router} />
    </StrictMode>,
)
