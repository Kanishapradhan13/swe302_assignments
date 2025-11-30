describe('Complete User Journey', () => {
  const timestamp = Date.now();
  const testUser = {
    username: `journeyuser${timestamp}`,
    email: `journeyuser${timestamp}@example.com`,
    password: 'JourneyTest123!'
  };

  it('should complete full user lifecycle from registration to article interaction', () => {
    // 1. Register new user
    cy.visit('/register');
    cy.get('input[placeholder="Username"]').type(testUser.username);
    cy.get('input[placeholder="Email"]').type(testUser.email);
    cy.get('input[placeholder="Password"]').type(testUser.password);
    cy.get('button[type="submit"]').click();

    // Should be logged in and redirected to home
    cy.url().should('eq', `${Cypress.config().baseUrl}/`);
    cy.contains(testUser.username).should('be.visible');

    // 2. Update profile
    cy.contains('Settings').click();
    cy.get('textarea[placeholder="Short bio about you"]').type('I am a test user on a journey');
    cy.contains('Update Settings').click();

    // 3. Create an article
    cy.contains('New Article').click();
    cy.get('input[placeholder="Article Title"]').type('My Journey Article');
    cy.get('input[placeholder="What\'s this article about?"]').type('Testing the complete user journey');
    cy.get('textarea[placeholder="Write your article (in markdown)"]').type('# Journey Test\n\nThis article tests the complete user workflow.');
    cy.get('input[placeholder="Enter tags"]').type('journey{enter}test{enter}');
    cy.get('button[type="submit"]').contains('Publish Article').click();

    // Should see the published article
    cy.contains('My Journey Article').should('be.visible');
    cy.contains('Testing the complete user journey').should('be.visible');

    // 4. Add a comment to own article
    cy.get('textarea[placeholder="Write a comment..."]').type('This is my first comment!');
    cy.contains('Post Comment').click();
    cy.contains('This is my first comment!').should('be.visible');

    // 5. Favorite own article
    cy.get('.btn-outline-primary').contains('Favorite').click();
    cy.get('.btn-primary').contains('Unfavorite').should('be.visible');

    // 6. Visit profile and verify article appears
    cy.visit(`/@${testUser.username}`);
    cy.contains('My Journey Article').should('be.visible');

    // 7. Edit the article
    cy.contains('My Journey Article').click();
    cy.contains('Edit Article').click();
    cy.get('input[placeholder="Article Title"]').clear().type('My Updated Journey Article');
    cy.get('button[type="submit"]').click();
    cy.contains('My Updated Journey Article').should('be.visible');

    // 8. Go to home feed and verify article is there
    cy.visit('/');
    cy.contains('Your Feed').click();
    cy.contains('My Updated Journey Article').should('be.visible');

    // 9. Logout
    cy.contains('Settings').click();
    cy.contains('Or click here to logout').click();
    cy.contains('Sign in').should('be.visible');
    cy.contains(testUser.username).should('not.exist');
  });

  it('should complete social interaction workflow', () => {
    // Register first user
    const user1 = {
      username: `social1${Date.now()}`,
      email: `social1${Date.now()}@example.com`,
      password: 'Social123!'
    };

    cy.visit('/register');
    cy.get('input[placeholder="Username"]').type(user1.username);
    cy.get('input[placeholder="Email"]').type(user1.email);
    cy.get('input[placeholder="Password"]').type(user1.password);
    cy.get('button[type="submit"]').click();

    // Create an article as first user
    cy.contains('New Article').click();
    cy.get('input[placeholder="Article Title"]').type('Article for Social Test');
    cy.get('input[placeholder="What\'s this article about?"]').type('Social interaction test');
    cy.get('textarea').type('Testing social features');
    cy.get('button[type="submit"]').click();

    const articleUrl = cy.url();

    // Logout
    cy.contains('Settings').click();
    cy.contains('Or click here to logout').click();

    // Register second user
    cy.fixture('users').then((users) => {
      const user2 = users.secondUser;

      // Login as second user
      cy.visit('/login');
      cy.get('input[placeholder="Email"]').type(user2.email);
      cy.get('input[placeholder="Password"]').type(user2.password);
      cy.get('button[type="submit"]').click();

      // Follow first user
      cy.visit(`/@${user1.username}`);
      cy.contains('Follow').click();
      cy.contains('Unfollow').should('be.visible');

      // View and favorite their article
      cy.contains('Article for Social Test').click();
      cy.get('.btn-outline-primary').contains('Favorite').click();
      cy.get('.btn-primary').contains('Unfavorite').should('be.visible');

      // Add a comment
      cy.get('textarea[placeholder="Write a comment..."]').type('Great article!');
      cy.contains('Post Comment').click();
      cy.contains('Great article!').should('be.visible');

      // Verify cannot edit other user's article
      cy.contains('Edit Article').should('not.exist');
      cy.contains('Delete Article').should('not.exist');
    });
  });

  it('should complete article discovery workflow', () => {
    cy.fixture('users').then((users) => {
      cy.login(users.testUser.email, users.testUser.password);
      cy.visit('/');

      // Browse global feed
      cy.contains('Global Feed').click();
      cy.get('.article-preview').should('have.length.at.least', 1);

      // Click on a tag
      cy.get('.tag-default').first().then(($tag) => {
        const tagText = $tag.text().trim();
        $tag.click();

        // Should filter by tag
        cy.url().should('include', `tag=${tagText}`);
      });

      // Browse articles and open one
      cy.get('.article-preview').first().find('h1').click();
      cy.url().should('include', '/article/');

      // Read and interact with article
      cy.get('.btn-outline-primary').contains('Favorite').click();
      cy.get('.btn-primary').contains('Unfavorite').should('be.visible');

      // Navigate back to feed
      cy.visit('/');
      cy.contains('Your Feed').click();

      // Verify favorited article appears in profile
      cy.visit(`/@${users.testUser.username}`);
      cy.contains('Favorited Articles').click();
      cy.url().should('include', 'favorites');
    });
  });
});
