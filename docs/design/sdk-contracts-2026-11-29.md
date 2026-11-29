# Anime and synchronization contracts

This release publishes the native anime TVDB episode mapping fields, explicit
native special-season presence, and boolean/legacy-string aired decoding.
The watched-list episode structs and original-episode/date query options are
included, preserving exact native watched states for independent consumers.

AddToList keeps the input-level convenience destination in Go but emits it on
each item. SyncSeason keeps season zero explicit. Redirect tests use a Location
response and disable following it; a redirect endpoint is not a JSON search.

All tests use httptest.Server and do not write to real accounts.
