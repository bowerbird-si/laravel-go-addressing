# laravel-go-addressing

Go port of [`galahad/laravel-addressing`](https://github.com/glhd/laravel-addressing) and [`commerceguys/addressing`](https://github.com/commerceguys/addressing) for Laravel for Go and standalone Go programs.

The root `addressing` package has no third-party dependencies and embeds compressed CLDR v48 country data, 206 country address formats, 12,153 hierarchical subdivisions, and 1,294 legacy subdivision updates. The `laraveladdressing` subpackage integrates with `go.laravel.com` v0.3.0 to provide the service provider, seven field validation rules, English and Brazilian Portuguese validation messages, and JSON endpoints for country and administrative-area pickers.

| If you want to… | Read |
| --- | --- |
| Install the module and run your first lookup or Laravel setup | [Getting started](getting-started.md) |
| Format addresses, inspect subdivisions, and match zones | [Formats, subdivisions, and formatting](formats-and-formatting.md) |
| Configure Laravel for Go validation rules, messages, and JSON routes | [Laravel integration](laravel.md) |
| Copy end-to-end recipes for shipping forms, pickers, and tax zones | [Cookbook](cookbook.md) |
| Map PHP calls, rules, and config keys to Go equivalents | [Migrating from PHP](migrating-from-php.md) |
| Diagnose sentinel errors, locale fallbacks, or form input quirks | [Troubleshooting](troubleshooting.md) |

Community package, not affiliated with Laravel.
