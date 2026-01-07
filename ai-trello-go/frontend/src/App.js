import React, { useState, useEffect } from 'react';
import './App.css';
import { getBoards, createBoard, getBoard, sendCommand } from './api';

function App() {
  const [boards, setBoards] = useState([]);
  const [currentBoard, setCurrentBoard] = useState(null);
  const [newBoardTitle, setNewBoardTitle] = useState('');
  const [command, setCommand] = useState('');
  const [error, setError] = useState(null);

  useEffect(() => {
    loadBoards();
  }, []);

  const loadBoards = async () => {
    try {
      const data = await getBoards();
      setBoards(data || []);
    } catch (err) {
      console.error("Failed to load boards", err);
    }
  };

  const handleCreateBoard = async (e) => {
    e.preventDefault();
    if (!newBoardTitle) return;
    try {
      const board = await createBoard(newBoardTitle);
      setBoards([...boards, board]);
      setNewBoardTitle('');
      setCurrentBoard(board);
    } catch (err) {
      console.error("Failed to create board", err);
    }
  };

  const handleSelectBoard = async (id) => {
    try {
      const board = await getBoard(id);
      setCurrentBoard(board);
    } catch (err) {
      console.error("Failed to load board", err);
    }
  };

  const handleSendCommand = async (e) => {
    e.preventDefault();
    if (!command || !currentBoard) return;
    try {
      await sendCommand(currentBoard.id, command);
      setCommand('');
      // Refresh board to see changes
      handleSelectBoard(currentBoard.id);
      setError(null);
    } catch (err) {
      console.error("Command failed", err);
      setError("I didn't understand that command. Try 'Add list \"Todo\"' or 'Add card \"Buy Milk\" to \"Todo\"'");
    }
  };

  return (
    <div className="App">
      <header className="App-header">
        <h1>AI Trello Clone</h1>
      </header>

      <div className="container">
        {/* Sidebar for Boards */}
        <div className="sidebar">
          <h3>Your Boards</h3>
          <ul>
            {boards.map(b => (
              <li key={b.id} onClick={() => handleSelectBoard(b.id)} className={currentBoard?.id === b.id ? 'active' : ''}>
                {b.title}
              </li>
            ))}
          </ul>
          <form onSubmit={handleCreateBoard}>
            <input
              type="text"
              placeholder="New Board Name"
              value={newBoardTitle}
              onChange={(e) => setNewBoardTitle(e.target.value)}
            />
            <button type="submit">+</button>
          </form>
        </div>

        {/* Main Board View */}
        <div className="main-content">
          {currentBoard ? (
            <>
              <div className="board-header">
                <h2>{currentBoard.title}</h2>
                <div className="ai-command-bar">
                  <form onSubmit={handleSendCommand}>
                    <input
                      type="text"
                      placeholder="✨ Ask AI to do something... (e.g., Add list 'Done')"
                      value={command}
                      onChange={(e) => setCommand(e.target.value)}
                    />
                    <button type="submit">Run</button>
                  </form>
                  {error && <p className="error-msg">{error}</p>}
                </div>
              </div>

              <div className="board-lists">
                {currentBoard.lists && currentBoard.lists.map(list => (
                  <div key={list.id} className="list">
                    <h3>{list.title}</h3>
                    <div className="cards">
                      {list.cards && list.cards.map(card => (
                        <div key={card.id} className="card">
                          {card.title}
                        </div>
                      ))}
                    </div>
                  </div>
                ))}
                {(!currentBoard.lists || currentBoard.lists.length === 0) && (
                   <p className="empty-state">No lists yet. Use the AI bar to create one!</p>
                )}
              </div>
            </>
          ) : (
            <div className="no-selection">
              <p>Select a board or create a new one to get started.</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default App;
