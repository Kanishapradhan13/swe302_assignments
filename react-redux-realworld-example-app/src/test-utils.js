// Test utilities for rendering components with Redux and Router
import React from 'react';
import { render } from '@testing-library/react';
import { Provider } from 'react-redux';
import { BrowserRouter } from 'react-router-dom';
import configureMockStore from 'redux-mock-store';

// Create mock store
const mockStore = configureMockStore([]);

/**
 * Render a component with Redux Provider and Router
 * @param {ReactElement} ui - Component to render
 * @param {Object} options - Render options
 * @param {Object} options.initialState - Initial Redux state
 * @param {Object} options.store - Mock Redux store (optional)
 * @returns {Object} Render result with store
 */
export function renderWithProviders(
  ui,
  {
    initialState = {},
    store = mockStore(initialState),
    ...renderOptions
  } = {}
) {
  function Wrapper({ children }) {
    return (
      <Provider store={store}>
        <BrowserRouter>
          {children}
        </BrowserRouter>
      </Provider>
    );
  }

  return {
    store,
    ...render(ui, { wrapper: Wrapper, ...renderOptions })
  };
}

/**
 * Create a mock store with default state
 * @param {Object} customState - Custom state to merge with defaults
 * @returns {Object} Mock Redux store
 */
export function createMockStore(customState = {}) {
  const defaultState = {
    common: {
      appName: 'Conduit',
      token: null,
      currentUser: null,
    },
    auth: {
      email: '',
      password: '',
      errors: null,
      inProgress: false,
    },
    articleList: {
      articles: [],
      articlesCount: 0,
      currentPage: 0,
      tag: null,
    },
    editor: {
      title: '',
      description: '',
      body: '',
      tagInput: '',
      tagList: [],
    },
    ...customState,
  };

  return mockStore(defaultState);
}

/**
 * Create mock article data
 * @param {Object} overrides - Properties to override
 * @returns {Object} Mock article
 */
export function createMockArticle(overrides = {}) {
  return {
    slug: 'test-article',
    title: 'Test Article',
    description: 'Test description',
    body: 'Test body',
    tagList: ['test', 'article'],
    createdAt: '2025-01-01T00:00:00.000Z',
    updatedAt: '2025-01-01T00:00:00.000Z',
    favorited: false,
    favoritesCount: 0,
    author: {
      username: 'testuser',
      bio: 'Test bio',
      image: 'https://api.realworld.io/images/demo-avatar.png',
      following: false,
    },
    ...overrides,
  };
}

/**
 * Create mock user data
 * @param {Object} overrides - Properties to override
 * @returns {Object} Mock user
 */
export function createMockUser(overrides = {}) {
  return {
    email: 'test@test.com',
    username: 'testuser',
    bio: 'Test bio',
    image: 'https://api.realworld.io/images/demo-avatar.png',
    token: 'jwt.token.here',
    ...overrides,
  };
}
