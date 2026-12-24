# Laravel for Go + Jetstream React (Headless UI) Starter Kit

## Introduction

A React starter kit based on Laravel Jetstream for [Laravel for Go](https://laravel.com/go/docs), providing a robust, modern starting point for building Go applications with a React frontend using [Inertia](https://inertiajs.com).

Inertia allows you to build modern, single-page React applications using classic server-side routing and handlers. This lets you enjoy the frontend power of React combined with the backend productivity of Laravel for Go and lightning-fast Vite compilation.

This starter kit is a port of the [Laravel Jetstream React (Headless UI) Starter Kit](https://github.com/adrum/laravel-jetstream-react-typescript) and utilizes React 19, TypeScript, Tailwind, and [Headless UI](https://headlessui.com) components. Laravel for Go has no Jetstream, Fortify, or Sanctum, so everything they provide lives in the kit's own code: login, registration, password reset, email verification, password confirmation, two-factor authentication, passkeys, teams with roles and email invitations, API tokens with abilities, browser sessions, account deletion, profile photos, and terms of service and privacy policy pages.

## Getting Started

You will need Go 1.27.4 or later, Node.js, and a database. Set `DATABASE_URL` in `.env` before running migrations.

The Laravel installer's `--using` option only supports PHP starter kits, so clone this repository instead:

```bash
git clone https://github.com/adrum/laravel-go-jetstream-react-typescript.git example-app
cd example-app
rm -rf .git && git init

cp .env.example .env
laravel key:generate

npm install
laravel install:features
laravel migrate

laravel dev
```

If you don't have the [Laravel CLI](https://laravel.com/go/docs/installation) installed, use `go run .` in place of `laravel` (for example, `go run . migrate`) and `npm run dev` in place of `laravel dev`.

## Choosing Features

`install:features` asks which authentication and Jetstream features you want to keep, and removes the code, routes, migrations, and tests for anything you leave out. It then removes itself. To skip the prompts, pass your answers as JSON:

```bash
laravel install:features --answers='{"auth_features":["registration","email-verification","2fa","passkeys"],"jetstream_features":["teams","api","account-deletion"]}'
```

Terms of service and profile photos are off by default, as in Jetstream. Selecting them turns them on. The installer deletes unselected features, so run it once on a fresh clone.

Passkeys use the [Laravel Go Passkeys](https://github.com/WendellAdriel/laravel-go-passkeys) package, which needs `APP_URL` to use a domain name such as `localhost` rather than an IP address.

## Documentation

Documentation for Laravel for Go can be found on the [Laravel website](https://laravel.com/go/docs). This project is not an official Laravel starter kit, but most of the documentation for [Jetstream](https://jetstream.laravel.com) applies to its features and frontend.

## Other Starter Kits

Find all my Laravel starter kits, for PHP, Go and Rust, in [adrum/laravel-starter-kits](https://github.com/adrum/laravel-starter-kits).

## License

The Laravel for Go + Jetstream React (Headless UI) starter kit is open-sourced software licensed under the MIT license.
