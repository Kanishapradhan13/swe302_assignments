# Assignment 3: Performance Testing & End-to-End Testing

## Overview
In this assignment, you will perform performance testing on the backend API using k6 and implement comprehensive end-to-end tests for the frontend application using Cypress. You'll learn to identify performance bottlenecks, establish performance baselines, and ensure the application works correctly from a user's perspective.

## Learning Objectives
- Conduct load, stress, and spike testing
- Analyze performance metrics and identify bottlenecks
- Write end-to-end tests that simulate real user workflows
- Implement performance budgets and monitoring
- Use industry-standard tools (k6, Cypress)

---

## Part A: Performance Testing with k6

### Prerequisites
- Backend running on `http://localhost:8080`
- k6 installed
- Understanding of HTTP APIs and performance metrics

---

## Task 1: k6 Setup and Configuration (10 points)

** You are encouraged to run it on k6 cloud and screenshot the dashboard for the report of tests conducted.**

### 1.1 Install k6

![alt text](<assets/image copy 29.png>)

### 1.2 Create k6 Project Structure

Create the following directory structure:
```
golang-gin-realworld-example-app/
├── k6-tests/
│   ├── load-test.js
│   ├── stress-test.js
│   ├── spike-test.js
│   ├── soak-test.js
│   ├── helpers.js
│   └── config.js

```
---

## Task 2: Load Testing (40 points)

### 2.1 Basic Load Test

Create `k6-tests/load-test.js`:

![alt text](<assets/image copy 30.png>)

#### Run Load Test
```bash
cd golang-gin-realworld-example-app/k6-tests
k6 run load-test.js

# Generate HTML report
k6 run --out json=load-test-results.json load-test.js
```
![alt text](<assets/image copy 33.png>)

### 2.2 Analyze Load Test Results

**Deliverable 2.2.1:** `k6-load-test-analysis.md`

[text](golang-gin-realworld-example-app/k6-load-test-analysis.md)(see here)

## Task 3: Stress Testing (30 points)

### 3.1 Implement Stress Test

Create `k6-tests/stress-test.js`:

![alt text](<assets/image copy 31.png>)

#### Run Stress Test
```bash
k6 run stress-test.js --out json=stress-test-results.json
```

![alt text](<assets/image copy 35.png>)

### 3.2 Analyze Stress Test Results

**Deliverable 3.2.1:** `k6-stress-test-analysis.md`

[text](golang-gin-realworld-example-app/k6-stress-test-analysis.md) (see here)

## Task 4: Spike Testing (20 points)

### 4.1 Implement Spike Test

Create `k6-tests/spike-test.js`:

**Deliverable 4.1.1:** Test sudden traffic spikes

![alt text](<assets/image copy 32.png>)

![alt text](<assets/image copy 34.png>)

### 4.2 Analyze Spike Test Results

**Deliverable 4.2.1:** `k6-spike-test-analysis.md`

[text](golang-gin-realworld-example-app/k6-spike-test-analysis.md)(see here)
---

## Task 5: Soak Testing (30 points)

### 5.1 Implement Soak Test

Create `k6-tests/soak-test.js`:

**Deliverable 5.1.1:** Test for memory leaks and degradation over time

![alt text](<assets/image copy 36.png>)

### 5.2 Analyze Soak Test Results

**Deliverable 5.2.1:** `k6-soak-test-analysis.md`

[text](golang-gin-realworld-example-app/k6-soak-test-analysis.md) (see here)
---

## Task 6: Performance Optimization (30 points)

Based on test results, implement optimizations:

### 6.1 Backend Optimizations

![alt text](<assets/image copy 37.png>)

**Deliverable 6.1.1:** `performance-optimizations.md`

[text](golang-gin-realworld-example-app/performance-optimizations.md)(see here)


## Part B: End-to-End Testing with Cypress

### Prerequisites
- Frontend running on `http://localhost:4100`
- Backend running on `http://localhost:8080`
- Cypress installed

---

## Task 7: Cypress Setup (10 points)

### 7.1 Install Cypress

```bash
cd react-redux-realworld-example-app

# Install Cypress
npm install --save-dev cypress

# Open Cypress for first time (creates folder structure)
npx cypress open
```

### 7.2 Configure Cypress

**Deliverable 7.2.1:** `cypress.config.js`


![alt text](<assets/image copy 38.png>)

### 7.3 Create Helper Commands

**Deliverable 7.3.1:** `cypress/support/commands.js`

### 7.4 Create Test Fixtures

**Deliverable 7.4.1:** `cypress/fixtures/users.json`

**Deliverable 7.4.2:** `cypress/fixtures/articles.json`

---

## Task 8: Authentication E2E Tests (30 points)

### 8.1 User Registration Tests

**Deliverable 8.1.1:** `cypress/e2e/auth/registration.cy.js`

### 8.2 User Login Tests

**Deliverable 8.2.1:** `cypress/e2e/auth/login.cy.js`

---

## Task 9: Article Management E2E Tests (40 points)

### 9.1 Article Creation Tests

**Deliverable 9.1.1:** `cypress/e2e/articles/create-article.cy.js`


### 9.2 Article Reading Tests

**Deliverable 9.2.1:** `cypress/e2e/articles/read-article.cy.js`


### 9.3 Article Update/Delete Tests

**Deliverable 9.3.1:** `cypress/e2e/articles/edit-article.cy.js`

---

## Task 10: Comments E2E Tests (25 points)

**Deliverable 10.1:** `cypress/e2e/articles/comments.cy.js`

---

## Task 11: User Profile & Feed E2E Tests (25 points)

**Deliverable 11.1:** `cypress/e2e/profile/user-profile.cy.js`

**Deliverable 11.2:** `cypress/e2e/feed/article-feed.cy.js`

---

## Task 12: Complete User Workflows (30 points)

**Deliverable 12.1:** `cypress/e2e/workflows/complete-user-journey.cy.js`

---

## Task 13: Cross-Browser Testing (20 points)

**Deliverable 13.1:** Run tests in multiple browsers

```bash
# Chrome (default)
npx cypress run

# Firefox
npx cypress run --browser firefox

# Edge (not applicable)
npx cypress run --browser edge

# Electron
npx cypress run --browser electron
```

**Deliverable 13.2:** `cross-browser-testing-report.md`

[text](react-redux-realworld-example-app/cross-browser-testing-report.md)(see here)

---


