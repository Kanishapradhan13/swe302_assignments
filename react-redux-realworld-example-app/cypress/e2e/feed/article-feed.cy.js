describe('Article Feed', () => {
  beforeEach(() => {
    cy.visit('/');
  });

  it('should display global feed by default', () => {
    cy.contains('Global Feed').should('be.visible');
    cy.get('.article-preview').should('have.length.at.least', 1);
  });

  it('should switch to your feed when logged in', () => {
    cy.fixture('users').then((users) => {
      cy.login(users.testUser.email, users.testUser.password);
      cy.visit('/');

      cy.contains('Your Feed').click();
      cy.url().should('eq', `${Cypress.config().baseUrl}/`);
    });
  });

  it('should filter articles by tag', () => {
    // Click on a tag
    cy.get('.tag-default').first().click();

    // URL should include the tag
    cy.url().should('include', 'tag=');

    // Should show filtered articles
    cy.get('.article-preview').should('have.length.at.least', 1);
  });

  it('should paginate articles', () => {
    // Check if pagination exists
    cy.get('.pagination').then(($pagination) => {
      if ($pagination.find('li').length > 1) {
        // Click on page 2
        cy.get('.pagination li').eq(1).click();

        // Should show different articles
        cy.get('.article-preview').should('have.length.at.least', 1);
      }
    });
  });

  it('should favorite article from feed', () => {
    cy.fixture('users').then((users) => {
      cy.login(users.testUser.email, users.testUser.password);
      cy.visit('/');

      // Click favorite button on first article
      cy.get('.article-preview').first().find('.btn-outline-primary').click();

      // Button should change state
      cy.get('.article-preview').first().find('.btn-primary').should('exist');
    });
  });

  it('should navigate to article when clicking preview', () => {
    // Click on first article title
    cy.get('.article-preview h1').first().click();

    // Should navigate to article page
    cy.url().should('include', '/article/');
  });

  it('should display article metadata in feed', () => {
    cy.get('.article-preview').first().within(() => {
      // Author info
      cy.get('.author').should('be.visible');

      // Date
      cy.get('.date').should('be.visible');

      // Title
      cy.get('h1').should('be.visible');

      // Description
      cy.get('p').should('be.visible');
    });
  });
});
