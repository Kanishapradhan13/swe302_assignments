import editorReducer from './editor';
import {
  EDITOR_PAGE_LOADED,
  EDITOR_PAGE_UNLOADED,
  UPDATE_FIELD_EDITOR,
  ADD_TAG,
  REMOVE_TAG,
  ARTICLE_SUBMITTED,
  ASYNC_START,
} from '../constants/actionTypes';

describe('editor reducer', () => {
  test('should return initial state', () => {
    expect(editorReducer(undefined, {})).toEqual({});
  });

  test('should handle EDITOR_PAGE_LOADED for new article', () => {
    const action = {
      type: EDITOR_PAGE_LOADED,
      payload: null,
    };

    const newState = editorReducer({}, action);

    expect(newState.articleSlug).toBe('');
    expect(newState.title).toBe('');
    expect(newState.description).toBe('');
    expect(newState.body).toBe('');
    expect(newState.tagInput).toBe('');
    expect(newState.tagList).toEqual([]);
  });

  test('should handle EDITOR_PAGE_LOADED with existing article', () => {
    const action = {
      type: EDITOR_PAGE_LOADED,
      payload: {
        article: {
          slug: 'test-article',
          title: 'Test Article',
          description: 'Test description',
          body: 'Test body content',
          tagList: ['javascript', 'testing'],
        },
      },
    };

    const newState = editorReducer({}, action);

    expect(newState.articleSlug).toBe('test-article');
    expect(newState.title).toBe('Test Article');
    expect(newState.description).toBe('Test description');
    expect(newState.body).toBe('Test body content');
    expect(newState.tagInput).toBe('');
    expect(newState.tagList).toEqual(['javascript', 'testing']);
  });

  test('should handle EDITOR_PAGE_UNLOADED and clear state', () => {
    const initialState = {
      articleSlug: 'test',
      title: 'Test',
      description: 'Description',
      body: 'Body',
      tagList: ['tag'],
    };

    const newState = editorReducer(initialState, { type: EDITOR_PAGE_UNLOADED });

    expect(newState).toEqual({});
  });

  test('should handle UPDATE_FIELD_EDITOR for title', () => {
    const initialState = { title: '', description: '', body: '' };
    const action = {
      type: UPDATE_FIELD_EDITOR,
      key: 'title',
      value: 'New Article Title',
    };

    const newState = editorReducer(initialState, action);

    expect(newState.title).toBe('New Article Title');
    expect(newState.description).toBe('');
  });

  test('should handle UPDATE_FIELD_EDITOR for body', () => {
    const initialState = { title: 'Test', body: '' };
    const action = {
      type: UPDATE_FIELD_EDITOR,
      key: 'body',
      value: 'This is the article content',
    };

    const newState = editorReducer(initialState, action);

    expect(newState.title).toBe('Test');
    expect(newState.body).toBe('This is the article content');
  });

  test('should handle ADD_TAG to article', () => {
    const initialState = {
      tagInput: 'newtag',
      tagList: ['javascript', 'react'],
    };

    const action = { type: ADD_TAG };

    const newState = editorReducer(initialState, action);

    expect(newState.tagList).toEqual(['javascript', 'react', 'newtag']);
    expect(newState.tagInput).toBe('');
  });

  test('should handle REMOVE_TAG from article', () => {
    const initialState = {
      tagList: ['javascript', 'react', 'testing'],
    };

    const action = {
      type: REMOVE_TAG,
      tag: 'react',
    };

    const newState = editorReducer(initialState, action);

    expect(newState.tagList).toEqual(['javascript', 'testing']);
  });

  test('should handle ARTICLE_SUBMITTED with success', () => {
    const initialState = { title: 'Test', inProgress: true };
    const action = {
      type: ARTICLE_SUBMITTED,
      payload: { article: { slug: 'test' } },
      error: false,
    };

    const newState = editorReducer(initialState, action);

    expect(newState.inProgress).toBe(null);
    expect(newState.errors).toBe(null);
  });

  test('should handle ARTICLE_SUBMITTED with errors', () => {
    const initialState = { title: 'Test', inProgress: true };
    const action = {
      type: ARTICLE_SUBMITTED,
      payload: { errors: { title: ["can't be blank"] } },
      error: true,
    };

    const newState = editorReducer(initialState, action);

    expect(newState.inProgress).toBe(null);
    expect(newState.errors).toEqual({ title: ["can't be blank"] });
  });

  test('should handle ASYNC_START for ARTICLE_SUBMITTED', () => {
    const initialState = { title: 'Test' };
    const action = {
      type: ASYNC_START,
      subtype: ARTICLE_SUBMITTED,
    };

    const newState = editorReducer(initialState, action);

    expect(newState.inProgress).toBe(true);
  });
});
