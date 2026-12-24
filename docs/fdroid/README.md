# F-Droid submission

`net.ludeo.oenoteq.yml` is the draft build recipe. The live copy belongs in [fdroiddata](https://gitlab.com/fdroid/fdroiddata) as `metadata/net.ludeo.oenoteq.yml`; once merged there, delete this one.

The store listing (texts, icon, screenshots) is read from `fastlane/metadata/android/` at the repository root, at the tagged commit.

1. Release as described in `android/Oenoteq/README.md`, so that the tagged commit holds the license, the listing and the literal version.
2. Fork fdroiddata on GitLab, create a branch named `net.ludeo.oenoteq` and copy the recipe to `metadata/`.
3. Replace `commit` with the full hash of the tagged commit (`git rev-parse v0.9.2^{commit}`).
4. Run `fdroid readmeta`, `fdroid rewritemeta net.ludeo.oenoteq`, `fdroid checkupdates --allow-dirty net.ludeo.oenoteq`, `fdroid lint net.ludeo.oenoteq` and `fdroid build -v -l net.ludeo.oenoteq`, or push and let GitLab CI run them.
5. Open a merge request titled `New App: net.ludeo.oenoteq`.

Later versions need no merge request: F-Droid picks up new `v*` tags. Tags with a suffix (`v1.0.0-beta`) are ignored.

## Signing key

F-Droid publishes the APK from our GitHub Release, signed with our key, so both channels can update each other. It rebuilds the tag from source and only accepts our APK (`Binaries`) if the two match and the certificate is the one in `AllowedAPKSigningKeys`. That value is the certificate's SHA-256 fingerprint, which is public:

```sh
apksigner verify --print-certs oenoteq-v0.9.1.apk
```

The build must therefore stay reproducible: a version whose rebuild differs is not published. v0.9.1 was checked by rebuilding it in F-Droid's image (`registry.gitlab.com/fdroid/fdroidserver:buildserver`, JDK 21; our CI uses JDK 25): with our signature copied onto it, the rebuild is byte-identical to the released APK. Check again after changing AGP, Kotlin or Gradle, or turning R8 on.

Don't replace an APK already attached to a release, and keep the `oenoteq-v<version>.apk` name: the recipe's URL depends on it.
