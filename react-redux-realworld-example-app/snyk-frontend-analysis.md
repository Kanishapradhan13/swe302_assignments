1. Dependency Vulnerabilities

Summary of vulnerable npm packages

A critical vulnerability was found in the form-data npm package, introduced via a transitive dependency chain involving superagent.
Vulnerability Name: Predictable Value Range from Previous Values [1]

Package Path: react-redux-realworld-example-app@0.1.0 > superagent@3.8.3 > form-data@2.3.3 [1]

Severity breakdown

Critical	1	CVSS 9.4 [1]

High	0	

Medium	5	

Low	0	

2. Code Vulnerabilities (from snyk code test)

"Hardcoded secrets"

**Vulnerability:** Use of Hardcoded Passwords
**Severity:** Low
**Path:** src/components/Login.test.js, line 128
**Information:** Do not hardcode passwords in code. A hardcoded password was found used in a password field during a static code analysis test

![alt text](<../assets/image copy 20.png>)

