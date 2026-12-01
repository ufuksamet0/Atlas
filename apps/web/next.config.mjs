const target = process.env.API_INTERNAL_URL || 'http://127.0.0.1:8090';
export default {
  turbopack: { root: process.cwd() },
  async rewrites() { return [{ source: '/backend/:path*', destination: `${target}/:path*` }]; },
  poweredByHeader: false,
  async headers() { return [{ source: '/:path*', headers: [{ key: 'X-Content-Type-Options', value: 'nosniff' }, { key: 'Referrer-Policy', value: 'no-referrer' }, { key: 'X-Frame-Options', value: 'DENY' }] }]; }
};
