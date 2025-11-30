import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import Editor from './Editor';
import { renderWithProviders } from '../test-utils';
import { UPDATE_FIELD_EDITOR, ADD_TAG, REMOVE_TAG } from '../constants/actionTypes';

// Mock agent
jest.mock('../agent', () => ({
  Articles: {
    create: jest.fn((article) => Promise.resolve({ article })),
    update: jest.fn((article) => Promise.resolve({ article })),
    get: jest.fn((slug) => Promise.resolve({ article: { slug } })),
  },
}));

// Mock ListErrors
jest.mock('./ListErrors', () => {
  return function ListErrors({ errors }) {
    if (!errors) return null;
    return <div data-testid="error-list">Errors</div>;
  };
});

describe('Editor Component', () => {
  const mockMatch = {
    params: {},
  };

  test('renders all form fields', () => {
    const initialState = {
      editor: {
        title: '',
        description: '',
        body: '',
        tagInput: '',
        tagList: [],
        inProgress: false,
      },
    };

    renderWithProviders(<Editor match={mockMatch} />, { initialState });

    expect(screen.getByPlaceholderText('Article Title')).toBeInTheDocument();
    expect(screen.getByPlaceholderText("What's this article about?")).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Write your article (in markdown)')).toBeInTheDocument();
    expect(screen.getByPlaceholderText('Enter tags')).toBeInTheDocument();
    expect(screen.getByText('Publish Article')).toBeInTheDocument();
  });

  test('updates fields on input change', () => {
    const initialState = {
      editor: {
        title: '',
        description: '',
        body: '',
        tagInput: '',
        tagList: [],
        inProgress: false,
      },
    };

    const { store } = renderWithProviders(<Editor match={mockMatch} />, { initialState });

    const titleInput = screen.getByPlaceholderText('Article Title');
    fireEvent.change(titleInput, { target: { value: 'My Test Article' } });

    const actions = store.getActions();
    expect(actions).toContainEqual({
      type: UPDATE_FIELD_EDITOR,
      key: 'title',
      value: 'My Test Article',
    });
  });

  test('adds tag when Enter is pressed', () => {
    const initialState = {
      editor: {
        title: '',
        description: '',
        body: '',
        tagInput: 'newtag',
        tagList: [],
        inProgress: false,
      },
    };

    const { store } = renderWithProviders(<Editor match={mockMatch} />, { initialState });

    const tagInput = screen.getByPlaceholderText('Enter tags');
    fireEvent.keyUp(tagInput, { keyCode: 13 });

    const actions = store.getActions();
    expect(actions).toContainEqual({ type: ADD_TAG });
  });

  test('removes tag when clicking remove button', () => {
    const initialState = {
      editor: {
        title: '',
        description: '',
        body: '',
        tagInput: '',
        tagList: ['javascript', 'react'],
        inProgress: false,
      },
    };

    const { store } = renderWithProviders(<Editor match={mockMatch} />, { initialState });

    expect(screen.getByText('javascript')).toBeInTheDocument();
    expect(screen.getByText('react')).toBeInTheDocument();

    const removeButtons = screen.getAllByClassName('ion-close-round');
    fireEvent.click(removeButtons[0]);

    const actions = store.getActions();
    expect(actions).toContainEqual({
      type: REMOVE_TAG,
      tag: 'javascript',
    });
  });
});
