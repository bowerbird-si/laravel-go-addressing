// Package laraveladdressing adds localized country and subdivision lookups,
// validation rules, and JSON routes to Laravel for Go. Install [New] in
// laravel.Options.Packages, or use [NewService] and the rules independently.
//
// The individual field rules accept strings. To validate optional fields
// submitted as empty strings in HTTP requests, preserve those fields in
// Laravel's ConvertEmptyStrings middleware (via its Except list).
//
// The adapter follows galahad/laravel-addressing 4.0.0
// (commit 38292f29022bd89cc3068a048badfec48517e260, MIT).
package laraveladdressing
