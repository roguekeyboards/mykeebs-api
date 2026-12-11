// Command mykeebs-migrate dumps a user's profile and every entity they own,
// with their images, to a local directory, and restores such a dump into
// another environment through the public REST API. It needs no AWS
// credentials.
//
// dump converts images to WebP no larger than 2560px, as mykeebs-web does on
// upload, and fails on an image the API would refuse on restore. Lookups are
// dumped for reference only and never restored.
//
// restore never renames a profile: into an account with no profile it creates
// one with the dumped username, failing before any write if another account
// holds it; into an account with a profile it replaces the fields and keeps
// the username.
package main
