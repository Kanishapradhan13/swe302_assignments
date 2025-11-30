# Assignment 2: Static & Dynamic Application Security Testing (SAST & DAST)

## Overview
In this assignment, you will perform security testing on the RealWorld Conduit application using both Static Application Security Testing (SAST) and Dynamic Application Security Testing (DAST) tools. You'll learn to identify, analyze, and remediate security vulnerabilities.

## Learning Objectives
- Understand the difference between SAST and DAST
- Use industry-standard security testing tools (Snyk, SonarQube, OWASP ZAP)
- Identify common security vulnerabilities (OWASP Top 10)
- Analyze security findings and prioritize remediation
- Implement security fixes and verify improvements

---

## Part A: Static Application Security Testing (SAST)

### Prerequisites
- Both backend and frontend code accessible
- Docker installed (for SonarQube)
- npm/Node.js and Go installed

---

## Task 1: SAST with Snyk 

### 1.1 Setup Snyk

#### Installation
```bash
# Install Snyk CLI
npm install -g snyk

# Authenticate (requires free Snyk account)
snyk auth
```
![alt text](<assets/image copy 16.png>)


### 1.2 Backend Security Scan (Go)

#### Run Snyk on Backend
```bash
cd golang-gin-realworld-example-app

# Test for vulnerabilities
snyk test

# Test and generate JSON report
snyk test --json > snyk-backend-report.json

# Test for open source vulnerabilities
snyk test --all-projects

# Monitor project (uploads to Snyk dashboard)
snyk monitor
```
![alt text](<assets/image copy 17.png>)

![alt text](<assets/image copy 18.png>)

#### Analyze Findings

[text](golang-gin-realworld-example-app/snyk-backend-analysis.md) (click here)


### 1.3 Frontend Security Scan (React)

#### Run Snyk on Frontend
```bash
cd react-redux-realworld-example-app

# Test for vulnerabilities
snyk test

# Generate JSON report
snyk test --json > snyk-frontend-report.json

# Test for code vulnerabilities (not just dependencies)
snyk code test

# Generate code analysis report
snyk code test --json > snyk-code-report.json

# Monitor project
snyk monitor
```
![alt text](<assets/image copy 19.png>)

![alt text](<assets/image copy 20.png>)

![alt text](<assets/image copy 21.png>)

![alt text](<assets/image copy 22.png>)

#### Analyze Findings

**Deliverable 1.3.1:** `snyk-frontend-analysis.md`

[text](react-redux-realworld-example-app/snyk-frontend-analysis.md)(click here)

### 1.4 Remediation Plan

**Deliverable 1.4.1:** `snyk-remediation-plan.md`

[text](react-redux-realworld-example-app/snyk-remediation-plan.md)(click here)

### 1.5 Implementation and Verification

[text](react-redux-realworld-example-app/snyk-fixes-applied.md)(click here)

---

## Task 2: SAST with SonarQube 

### 2.1 Setup SonarQube

setup Sonarqube via the cloud hosted method.

https://docs.sonarsource.com/sonarqube-cloud/getting-started/github

#### Analyze Results

![alt text](<assets/image copy 23.png>)

![alt text](<assets/image copy 24.png>)

![alt text](<assets/image copy 25.png>)

![alt text](<assets/image copy 26.png>)

## Part B: Dynamic Application Security Testing (DAST)

## Task 3: DAST with OWASP ZAP 

### 3.1 Setup OWASP ZAP

#### Installation

**Option 1: Download Desktop App**
- Visit [https://www.zaproxy.org/download/](https://www.zaproxy.org/download/)
- Download for your OS
- Install and launch

**Option 2: Docker**
```bash
docker pull zaproxy/zap-stable
```

### 3.2 Prepare Application for Testing

#### Start Full Stack
```bash
# Terminal 1: Backend
cd golang-gin-realworld-example-app
go run hello.go

# Terminal 2: Frontend
cd react-redux-realworld-example-app
npm start
```
![alt text](<assets/image copy 27.png>)

#### Create Test User
1. Navigate to `http://localhost:4100`
2. Register a test account: `security-test@example.com`
   password: SecurePass123!
3. Create some sample articles
4. Document credentials for ZAP context

![alt text](<assets/image copy 28.png>)

