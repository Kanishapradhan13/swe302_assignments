import articleListReducer from './articleList';
import {
  HOME_PAGE_LOADED,
  HOME_PAGE_UNLOADED,
  SET_PAGE,
  APPLY_TAG_FILTER,
  ARTICLE_FAVORITED,
  ARTICLE_UNFAVORITED,
} from '../constants/actionTypes';
import { createMockArticle } from '../test-utils';

describe('articleList reducer', () => {
  test('should return initial state', () => {
    expect(articleListReducer(undefined, {})).toEqual({});
  });

  test('should handle HOME_PAGE_LOADED with articles', () => {
    const mockArticles = [
      createMockArticle({ slug: 'article-1', title: 'Article 1' }),
      createMockArticle({ slug: 'article-2', title: 'Article 2' }),
    ];

    const action = {
      type: HOME_PAGE_LOADED,
      payload: [
        { tags: ['javascript', 'react'] },
        { articles: mockArticles, articlesCount: 2 },
      ],
      pager: jest.fn(),
      tab: 'all',
    };

    const newState = articleListReducer({}, action);

    expect(newState.articles).toHaveLength(2);
    expect(newState.articlesCount).toBe(2);
    expect(newState.tags).toEqual(['javascript', 'react']);
    expect(newState.currentPage).toBe(0);
    expect(newState.tab).toBe('all');
  });

  test('should handle HOME_PAGE_UNLOADED', () => {
    const initialState = {
      articles: [createMockArticle()],
      articlesCount: 1,
      currentPage: 0,
    };

    const newState = articleListReducer(initialState, { type: HOME_PAGE_UNLOADED });

    expect(newState).toEqual({});
  });

  test('should handle SET_PAGE to update current page', () => {
    const mockArticles = [createMockArticle()];
    const initialState = {
      articles: mockArticles,
      articlesCount: 25,
      currentPage: 0,
    };

    const action = {
      type: SET_PAGE,
      payload: { articles: mockArticles, articlesCount: 25 },
      page: 2,
    };

    const newState = articleListReducer(initialState, action);

    expect(newState.currentPage).toBe(2);
    expect(newState.articles).toEqual(mockArticles);
    expect(newState.articlesCount).toBe(25);
  });

  test('should handle APPLY_TAG_FILTER', () => {
    const mockArticles = [
      createMockArticle({ tagList: ['javascript'] }),
      createMockArticle({ tagList: ['javascript'] }),
    ];

    const initialState = {
      articles: [],
      articlesCount: 0,
      currentPage: 0,
      tag: null,
    };

    const action = {
      type: APPLY_TAG_FILTER,
      payload: { articles: mockArticles, articlesCount: 2 },
      pager: jest.fn(),
      tag: 'javascript',
    };

    const newState = articleListReducer(initialState, action);

    expect(newState.articles).toEqual(mockArticles);
    expect(newState.articlesCount).toBe(2);
    expect(newState.tag).toBe('javascript');
    expect(newState.currentPage).toBe(0);
    expect(newState.tab).toBe(null);
  });

  test('should handle ARTICLE_FAVORITED and update article', () => {
    const mockArticles = [
      createMockArticle({ slug: 'article-1', favorited: false, favoritesCount: 0 }),
      createMockArticle({ slug: 'article-2', favorited: false, favoritesCount: 5 }),
    ];

    const initialState = {
      articles: mockArticles,
      articlesCount: 2,
    };

    const action = {
      type: ARTICLE_FAVORITED,
      payload: {
        article: {
          slug: 'article-1',
          favorited: true,
          favoritesCount: 1,
        },
      },
    };

    const newState = articleListReducer(initialState, action);

    expect(newState.articles[0].favorited).toBe(true);
    expect(newState.articles[0].favoritesCount).toBe(1);
    expect(newState.articles[1].favorited).toBe(false);
    expect(newState.articles[1].favoritesCount).toBe(5);
  });

  test('should handle ARTICLE_UNFAVORITED and update article', () => {
    const mockArticles = [
      createMockArticle({ slug: 'article-1', favorited: true, favoritesCount: 10 }),
      createMockArticle({ slug: 'article-2', favorited: false, favoritesCount: 5 }),
    ];

    const initialState = {
      articles: mockArticles,
      articlesCount: 2,
    };

    const action = {
      type: ARTICLE_UNFAVORITED,
      payload: {
        article: {
          slug: 'article-1',
          favorited: false,
          favoritesCount: 9,
        },
      },
    };

    const newState = articleListReducer(initialState, action);

    expect(newState.articles[0].favorited).toBe(false);
    expect(newState.articles[0].favoritesCount).toBe(9);
    expect(newState.articles[1].favorited).toBe(false);
    expect(newState.articles[1].favoritesCount).toBe(5);
  });
});
