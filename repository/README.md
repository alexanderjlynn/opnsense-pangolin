# Publishing package updates

Build `os-pangolin` using the scripts in the main README. Increase `PLUGIN_VERSION` in `plugin/Makefile` for each new release and reset `PLUGIN_REVISION` when the version changes. Verify with `pkg version -t OLD_VERSION NEW_VERSION` that pkg considers the next package an upgrade. Export the new package with these steps on FreeBSD with pkg and OpenSSL.

```sh
sh repository/make-feed.sh dist/os-pangolin-VERSION.pkg /path/to/pangolin-repo.key site
```

Use the original private signing key. The script checks that it corresponds to the public key clients trust. Back up the private key securely outside any Git checkout used for publication.

Copy the contents of `site/` into a checkout of `gh-pages`, including `.nojekyll`. Keep previously published package files in `All/` so clients with cached catalogs can still fetch them. Commit and push the Pages branch with the new package and catalog together. Verify that `pkg update -r Pangolin` accepts the signed catalog and that the new version is indexed before publishing the matching GitHub release. Attach the package and its SHA-256 checksum to the GitHub release.
