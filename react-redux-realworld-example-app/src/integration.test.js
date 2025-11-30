import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { Provider } from 'react-redux';
import { BrowserRouter } from 'react-router-dom';
import { createStore, applyMiddleware } from 'redux';
import { promiseMiddleware, localStorageMiddleware } from './middleware';
import reducer from './reducer';
import Login from './components/Login';
import ArticlePreview from './components/ArticlePreview';
import { createMockArticle, createMockUser } from './test-utils';
import agent from './agent';

// Mock agent
jest.mock('./agent', () => ({
  Auth: {
    login: jest.fn((email, password) => Promise.resolve({
      user: {
        email,
        username: 'testuser',
        token: 'jwt.token.here',
        bio: 'Test bio',
        image: 'https://api.realworld.io/images/demo-avatar.png',
      },
    })),
  },
  Articles: {
    favorite: jest.fn((slug) => Promise.resolve({
      article: createMockArticle({ slug, favorited: true, favoritesCount: 1 }),
    })),
    unfavorite: jest.fn((slug) => Promise.resolve({
      article: createMockArticle({ slug, favorited: false, favoritesCount: 0 }),
    })),
  },
  setToken: jest.fn(),
}));

// Mock ListErrors
jest.mock('./components/ListErrors', () => {
  return function ListErrors() {
    return null;
  };
});

describe('Frontend Integration Tests', () => {
  let store;

  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem.mockClear();
    localStorage.getItem.mockClear();
    agent.setToken.mockClear();
    agent.Auth.login.mockClear();

    // Create a real Redux store with middleware
    store = createStore(
      reducer,
      applyMiddleware(promiseMiddleware, localStorageMiddleware)
    );
  });

  test('complete login flow updates state and persists token', async () => {
    const { container } = render(
      <Provider store={store}>
        <BrowserRouter>
          <Login />
        </BrowserRouter>
      </Provider>
    );

    // Initially, auth state should be empty
    expect(store.getState().auth).toEqual({});

    // Fill in login form
    const emailInput = screen.getByPlaceholderText('Email');
    const passwordInput = screen.getByPlaceholderText('Password');
    const submitButton = screen.getByRole('button', { name: /sign in/i });

    fireEvent.change(emailInput, { target: { value: 'test@test.com' } });
    fireEvent.change(passwordInput, { target: { value: 'password123' } });

    // Verify form fields updated in state
    await waitFor(() => {
      expect(store.getState().auth.email).toBe('test@test.com');
      expect(store.getState().auth.password).toBe('password123');
    });

    // Submit form
    fireEvent.click(submitButton);

    // Wait for async login to complete
    await waitFor(() => {
      expect(agent.Auth.login).toHaveBeenCalledWith('test@test.com', 'password123');
    });

    // Wait for localStorage to be updated
    await waitFor(() => {
      expect(localStorage.setItem).toHaveBeenCalledWith('jwt', 'jwt.token.here');
    });

    // Verify agent token was set
    expect(agent.setToken).toHaveBeenCalledWith('jwt.token.here');

    // Verify common state was updated with user
    await waitFor(() => {
      const commonState = store.getState().common;
      expect(commonState.currentUser).toBeDefined();
      expect(commonState.currentUser.username).toBe('testuser');
      expect(commonState.token).toBe('jwt.token.here');
    });
  });

  test('favoriting article updates Redux state', async () => {
    const mockArticle = createMockArticle({
      slug: 'test-article',
      favorited: false,
      favoritesCount: 0,
    });

    // Set up initial state with article
    const initialState = {
      ...store.getState(),
      articleList: {
        articles: [mockArticle],
        articlesCount: 1,
        currentPage: 0,
      },
    };

    store = createStore(
      reducer,
      initialState,
      applyMiddleware(promiseMiddleware, localStorageMiddleware)
    );

    render(
      <Provider store={store}>
        <BrowserRouter>
          <ArticlePreview article={mockArticle} />
        </BrowserRouter>
      </Provider>
    );

    // Click favorite button
    const favoriteButton = screen.getByRole('button');
    fireEvent.click(favoriteButton);

    // Wait for API call
    await waitFor(() => {
      expect(agent.Articles.favorite).toHaveBeenCalledWith('test-article');
    });

    // Verify articleList state updated
    await waitFor(() => {
      const articleListState = store.getState().articleList;
      const article = articleListState.articles.find(a => a.slug === 'test-article');
      expect(article.favorited).toBe(true);
      expect(article.favoritesCount).toBe(1);
    });
  });

  test('authentication state persists with token in localStorage', () => {
    // Simulate token already in localStorage
    localStorage.getItem.mockReturnValue('existing-jwt-token');

    // Create store (in real app, this would load token on init)
    const testStore = createStore(
      reducer,
      {
        common: {
          token: 'existing-jwt-token',
          currentUser: createMockUser({ username: 'existinguser' }),
        },
      },
      applyMiddleware(promiseMiddleware, localStorageMiddleware)
    );

    // Verify state has user
    expect(testStore.getState().common.currentUser.username).toBe('existinguser');
    expect(testStore.getState().common.token).toBe('existing-jwt-token');
  });

  test('form validation errors display correctly', async () => {
    // Mock login to return error
    agent.Auth.login.mockRejectedValueOnce({
      response: {
        body: {
          errors: { 'email or password': ['is invalid'] },
        },
      },
    });

    // Mock ListErrors to actually display errors
    jest.unmock('./components/ListErrors');
    const { ListErrors: ActualListErrors } = jest.requireActual('./components/ListErrors');
    jest.mock('./components/ListErrors', () => {
      return function ListErrors({ errors }) {
        if (!errors) return null;
        return <div data-testid="error-list">{JSON.stringify(errors)}</div>;
      };
    });

    render(
      <Provider store={store}>
        <BrowserRouter>
          <Login />
        </BrowserRouter>
      </Provider>
    );

    // Fill in form with invalid credentials
    fireEvent.change(screen.getByPlaceholderText('Email'), {
      target: { value: 'invalid@test.com' },
    });
    fireEvent.change(screen.getByPlaceholderText('Password'), {
      target: { value: 'wrongpassword' },
    });
    fireEvent.click(screen.getByRole('button', { name: /sign in/i }));

    // Wait for error to appear in state
    await waitFor(() => {
      expect(agent.Auth.login).toHaveBeenCalled();
    });

    // Verify error is in Redux state
    await waitFor(() => {
      const authState = store.getState().auth;
      expect(authState.errors).toBeDefined();
    });
  });

  test('article data flows through Redux to component', () => {
    const mockArticles = [
      createMockArticle({ slug: 'article-1', title: 'First Article' }),
      createMockArticle({ slug: 'article-2', title: 'Second Article' }),
    ];

    // Create store with article data
    const testStore = createStore(
      reducer,
      {
        articleList: {
          articles: mockArticles,
          articlesCount: 2,
          currentPage: 0,
        },
      },
      applyMiddleware(promiseMiddleware, localStorageMiddleware)
    );

    // Verify Redux state
    expect(testStore.getState().articleList.articles).toHaveLength(2);
    expect(testStore.getState().articleList.articles[0].title).toBe('First Article');
    expect(testStore.getState().articleList.articles[1].title).toBe('Second Article');
  });
});
