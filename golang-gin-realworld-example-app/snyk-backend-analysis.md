## Vulnerability: Heap-based Buffer Overflow in github.com

**Severity**: High (CVSS 7.3)
**Package:** github.com
**Version:** Affected versions are those less than 1.14.18 (specifically introduced via 1.14.15 and 1.14.16 in the dependency chain).
**CVE:** CVE-2023-7104
**Description:** This package is vulnerable to a Heap-based Buffer Overflow via the sessionReadRecord function in the ext/session/sqlite3session.c file. An attacker can cause a program crash or execute arbitrary code by manipulating the input to trigger the overflow.
**Fix:** Upgrade github.com to version 1.14.18 or higher.
**Vulnerability Type:** CWE-122 (Heap-based Buffer Overflow)
**Exploit Scenario:** The exploit maturity is listed as "Proof of Concept".


## Vulnerability: Access Restriction Bypass in github.com

**Severity:** High (CVSS 7.5)
**Package:** github.com
**Version:** Affected versions include @3.2.0
**CVE:** CVE-2020-26160
**Description:** This package is vulnerable to an Access Restriction Bypass. If the aud (audience) claim happens to be []string{""}, as allowed by the specification, a type assertion fails, causing audience verification to succeed even if the actual audiences passed are incorrect, provided Required is set to false.
**Fix:** Upgrade to version 4.0.0-preview1 or higher.
**Vulnerability Type:** CWE-287 (Improper Authentication)
**Exploit Scenario:** The exploit maturity is listed as "No Known Exploit".




