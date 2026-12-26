module.exports = {
  content: ['./public/index.html', './src/**/*.{js,jsx}'],
  // Built at runtime as `hover:${classes.textPrimary}`, so Tailwind can't find it
  safelist: ['hover:text-[var(--text-primary)]'],
  plugins: [require('@tailwindcss/forms'), require('@tailwindcss/container-queries')],
};
