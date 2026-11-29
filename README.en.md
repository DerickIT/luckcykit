<p align="center">
  <img src="assets/readme/luckytv-wordmark.svg" width="560" alt="LuckyTV — AI video creation workspace">
</p>

<p align="center"><strong>Local-first · AI-native · Editable workflows</strong></p>

<p align="center">
  Connect scripts, media, models, and editing steps on a freeform canvas.<br>
  Keep the creative process and its results in a project you can continue to edit.
</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="https://github.com/glanderness/LuckyTV/releases/latest">Download desktop app</a> ·
  <a href="QUICKSTART.md">Quick start</a> ·
  <a href="docs/content/docs/overview/features.mdx">Feature list</a> ·
  <a href="docs/index.md">All documentation</a>
</p>

<p align="center">
  <a href="https://github.com/glanderness/LuckyTV/releases/latest"><img src="https://img.shields.io/github/v/release/glanderness/LuckyTV?style=flat-square&amp;label=Latest%20release&amp;labelColor=303030&amp;color=525252" alt="Latest stable release"></a>
  <a href="https://github.com/glanderness/LuckyTV/stargazers"><img src="https://img.shields.io/github/stars/glanderness/LuckyTV?style=flat-square&amp;logo=github&amp;label=Stars&amp;labelColor=303030&amp;color=E86C36" alt="GitHub stars"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Source%20Available-525252?style=flat-square&amp;labelColor=303030" alt="Source-available license; see LICENSE for terms"></a>
</p>

## What is LuckyTV

LuckyTV is an AI short-drama and video creation workspace that runs locally or in a self-hosted environment. The local desktop workspace does not require an account: projects, canvases, media, task records, and model settings stay on your machine. The app connects to a model provider or other service only when you start generation or use a feature that requires network access.

## Core capabilities

- **Canvas-based creation**: Organize scripts, images, video, audio, and generated results with nodes and connections. Import media, edit prompts, review generation history, and keep iterating.
- **Bring your own models**: Configure your own API keys and connect built-in providers, OpenAI-compatible services, local model servers, or protocol plugins. Available capabilities depend on the selected service; providers may charge for generation.
- **Creative assistant and Skills**: Let the assistant prepare a plan around your canvas and proceed after confirmation. Install and manage creative methods through the Skills marketplace, or connect external Agents to the local workspace over MCP.
- **Reusable workflows**: Package canvas steps as versioned templates and run them again with different inputs. Local media processing can be combined with model generation.
- **Projects, assets, and editing**: Organize chapters and media by project, then arrange clips, subtitles, and exports on a timeline. Transcription and other features may require local services and tools.
- **Local data and recovery**: Workspace data stays local. Task state, generation results, and diagnostics help you follow progress, retrieve results, and investigate failures.

See the [feature list](docs/content/docs/overview/features.mdx) for detailed capabilities, entry points, and current limitations.

## Get started

1. Download a desktop package from [LuckyTV Releases](https://github.com/glanderness/LuckyTV/releases/latest).
2. Follow the [installation guide](docs/desktop-install.md). Packages and installation steps differ for Windows, macOS, and the Ubuntu 24.04 x64 DEB.
3. The app opens directly into a local workspace. Add an available provider in Model Settings, then create a project or canvas.

Generation requires a reachable model service and appropriate credentials, and may incur provider charges. See the [Quick Start guide](QUICKSTART.md) for installation details, model setup, and building from source.

## Deployment and development

The desktop app is the recommended path for individual users. For a self-hosted web workspace, the repository includes a Docker Compose configuration: the web app is available on port 3000, the backend API stays on the Compose network, and SQLite data and media use a persistent volume. This configuration is for a single-host workspace; it does not by itself provide a configured multi-user SaaS service.

- [Docker Compose configuration](docker-compose.yml)
- [Local-first architecture and data boundaries](docs/local-first-architecture.md)
- [Desktop and backend local development](docs/desktop-local-development.md)
- [Linux installation guide](docs/linux-install.md)

Cloud accounts, payments, and hosted models are separate optional service capabilities that require their own deployment, configuration, and acceptance. They are not prerequisites for local use or generation through your own model providers.

## Security and data

Model requests send the prompts or reference media needed by the provider you configure. LuckyTV does not automatically sync the local workspace to SaaS storage. Use providers you trust, and protect API keys, workspace data, databases, and backups.

Production deployments must use HTTPS, set explicit `CANVAS_CORS_ORIGINS`, and restrict access to data directories and key files. Never commit real secrets, `.env` files, databases, or backups. See the [security policy](SECURITY.md) and [local-first architecture](docs/local-first-architecture.md).

## Documentation and contributing

- [Documentation index](docs/index.md)
- [Feature list](docs/content/docs/overview/features.mdx)
- [Quick Start](QUICKSTART.md)
- [Desktop installation](docs/desktop-install.md) · [Linux installation](docs/linux-install.md) · [Desktop releases](docs/desktop-release.md)
- [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md)
- [License](LICENSE) · [License scope guide](docs/content/docs/overview/licensing.mdx) · [Third-party notices](NOTICE)

Contributions through GitHub Issues and Pull Requests are welcome. LuckyTV uses a source-available license; different files and historical content may have different terms. Please read [LICENSE](LICENSE), the [license scope guide](docs/content/docs/overview/licensing.mdx), and [NOTICE](NOTICE).
