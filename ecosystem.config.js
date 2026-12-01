module.exports = {
  apps: [
    {
      name: "web-go",
      script: "go",
      args: "run main.go",
      cwd: "/data/data/com.termux/files/home/web-go",
      autorestart: true
    },
    {
      name: "cf-tunnel",
      script: "cloudflared",
      args: "tunnel --url http://localhost:8081",
      cwd: "/data/data/com.termux/files/home/web-go",
      autorestart: true
    }
  ]
};
