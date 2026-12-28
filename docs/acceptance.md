# Acceptance scope
- Direct protocol implementation tests with synthetic authorized loopback device fixtures. See docs/test-results.txt.
- SDK discovery tested through ListDevices, validates remote identity and rejects invalid schema. Full live SDK endpoints and managed runtime broker binding still need target platform and device ACL.
- No production registry digest, signed catalog, actual hardware acceptance, platform installation or approval claimed by local test.
- Publish only after actual registry image and dual arch digests verified. Use version 1.0.0, ID yeelight, license Apache-2.0 first-party, market links to actual tagged repo README. Local candidate install manifest contains registry tag; example catalog image ID placeholder must be replaced. 
