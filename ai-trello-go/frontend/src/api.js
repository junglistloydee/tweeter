import axios from 'axios';

const API_URL = 'http://localhost:8080/api';

export const getBoards = async () => {
    const response = await axios.get(`${API_URL}/boards`);
    return response.data;
};

export const createBoard = async (title) => {
    const response = await axios.post(`${API_URL}/boards`, { title });
    return response.data;
};

export const getBoard = async (id) => {
    const response = await axios.get(`${API_URL}/boards/${id}`);
    return response.data;
};

export const createList = async (boardId, title) => {
    const response = await axios.post(`${API_URL}/boards/${boardId}/lists`, { title });
    return response.data;
};

export const createCard = async (boardId, listName, title) => {
    const response = await axios.post(`${API_URL}/boards/${boardId}/cards`, {
        list_name: listName,
        title: title
    });
    return response.data;
};

export const sendCommand = async (boardId, command) => {
    const response = await axios.post(`${API_URL}/command`, {
        board_id: boardId,
        command: command
    });
    return response.data;
};
