/** @type {import('tailwindcss').Config} */
export default {
    content: ['./src/**/*.{html,js,svelte,ts}'],
    theme: {
        extend: {
            colors: {
                // Instagram-inspired palette
                'ig-primary': '#E1306C',
                'ig-secondary': '#833AB4',
                'ig-orange': '#F77737',
                'ig-yellow': '#FCAF45',
                'ig-blue': '#405DE6',
            },
        },
    },
    plugins: [],
}
