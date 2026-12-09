# Installation and Configuration

- [Introduction](#introduction)
- [Installation](#installation)
- [Configuration](#configuration)
    - [Credentials](#credentials)
    - [The project](#the-project)
    - [Changing settings in code](#changing-settings-in-code)

<a name="introduction"></a>
## Introduction

The `fcm` package adds a Firebase Cloud Messaging notification channel to Laravel Go. It sends push notifications and data messages to Android, iOS, and web apps through FCM's HTTP v1 API. It gets access tokens with [`golang.org/x/oauth2/google`](https://pkg.go.dev/golang.org/x/oauth2/google) and sends every request, the token requests included, through Laravel's HTTP client.

The channel sends messages; it doesn't register devices or manage topic subscriptions. Your app gets a registration token from the Firebase SDK and sends it to your server, which stores it, as [Routing Notifications](routing.md) describes.

<a name="installation"></a>
## Installation

Add the module to your application:

```shell
go get github.com/sanlilab/laravel-go-channels/fcm
```

Then list the package in `bootstrap/app.go`:

```go
import "github.com/sanlilab/laravel-go-channels/fcm"

Packages: []laravel.Package{fcm.New()},
```

The package reads its [configuration](#configuration) and registers the `fcm` notification channel. A notification uses the channel by adding an `fcm.Message` to its `Channels`, as [Writing Messages](sending.md) shows.

<a name="configuration"></a>
## Configuration

The package reads these environment variables into `fcm.Config`:

| Variable | Field | Means | Default |
| --- | --- | --- | --- |
| `FCM_CREDENTIALS` | `Credentials` | The path of a service account key file | Google's application default credentials |
| `FCM_PROJECT_ID` | `ProjectID` | The Firebase project that sends | The project the credentials name |
| `FCM_API_URL` | `APIURL` | FCM's base URL | `https://fcm.googleapis.com` |
| None | `Timeout` | How long one request to FCM or to Google's token endpoint may take | 30 seconds |

```shell
FCM_CREDENTIALS="storage/firebase.json"
```

The application refuses to start when `FCM_API_URL` isn't an `http` or `https` URL, when the file in `FCM_CREDENTIALS` can't be read or isn't a service account key, or when that file names no project and `FCM_PROJECT_ID` isn't set.

<a name="credentials"></a>
### Credentials

In the Firebase console, open *Project settings*, then *Service accounts*, and choose *Generate new private key*. Save the JSON file outside your public directory, keep it out of version control, and set `FCM_CREDENTIALS` to its path. A relative path resolves against the directory the application runs in.

The key file holds a private key: anyone with it can send messages to your apps. `fcm.Config` holds only the file's path, and the channel never logs the file's contents or an access token.

Without `FCM_CREDENTIALS`, the channel uses Google's application default credentials on its first send. It looks for, in order:

1. The key file in the `GOOGLE_APPLICATION_CREDENTIALS` environment variable.
2. The credentials that `gcloud auth application-default login` saved, for development.
3. The metadata server, when the application runs on Google Cloud, such as Cloud Run or GKE, with a service account attached.

User credentials from the second option often don't name a project, so set `FCM_PROJECT_ID` with them.

Whichever account you use needs permission to send FCM messages, such as the *Firebase Cloud Messaging API Admin* role, and the project needs the *Firebase Cloud Messaging API* enabled.

The channel loads the credentials on its first send and keeps them, with their access token, for the life of the application. It asks Google for a new access token shortly before the old one expires.

<a name="the-project"></a>
### The project

Messages go to `<FCM_API_URL>/v1/projects/<project>/messages:send`. The project is `FCM_PROJECT_ID` when it's set, and otherwise the `project_id` in the credentials. Set `FCM_PROJECT_ID` when the credentials belong to another project than your Firebase project, or when they don't name one.

<a name="changing-settings-in-code"></a>
### Changing settings in code

`fcm.New` takes functions that change the settings after the package reads them from the environment:

```go
Packages: []laravel.Package{
	fcm.New(func(cfg *fcm.Config) {
		cfg.Timeout = 10 * time.Second
	}),
},
```
