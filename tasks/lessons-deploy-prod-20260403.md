# Lessons Learned — Production Deployment 2026-04-03

1. **Always check server architecture before cross-compiling.** Server 209 is ARM64 (aarch64), not x86_64. First binary failed with "Exec format error". Fix: `GOARCH=arm64`.

2. **CORS headers must be set in exactly one place.** When both nginx and Go backend add `Access-Control-Allow-Origin`, browsers see duplicate values and reject the request. Solution: nginx does pure proxying, Go handles CORS.

3. **go-chi/cors with `AllowedOrigins: ["*"]` sends literal `*`.** When `AllowCredentials: true`, browsers reject `*`. Use `AllowOriginFunc` to reflect the actual origin.

4. **SSH heredoc escaping for nginx configs.** Bash `$uri` gets interpolated inside double-quoted heredocs. Use single-quoted heredoc delimiters (`<< 'EOF'`) to preserve nginx variables.

5. **macOS tar creates `._` resource fork files.** These are harmless on Linux but add noise. Can be avoided with `COPYFILE_DISABLE=1 tar`.
