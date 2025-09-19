let ws = null;
let username = '';
const statusDiv = document.getElementById('status');

function updateStatus(message, isError = false) {
    statusDiv.textContent = message;
    statusDiv.style.color = isError ? 'red' : 'green';
}

document.getElementById('login-button').addEventListener('click', async () => {
    const userInput = document.getElementById('user-input');
    username = userInput.value.trim();
    if (!username) {
        updateStatus('Digite um username.', true);
        return;
    }

    try {
        updateStatus('Fazendo login...');
        const response = await fetch('/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ user: username })
        });
        const data = await response.json();
        if (response.ok) {
        updateStatus('Login realizado. Conectando ao chat...');
        // Conecta WS com token
        ws = new WebSocket(`ws://localhost:8080/ws?token=${data.token}`);
                    
        ws.onopen = () => {
            console.log('Conectado!');
            updateStatus('Conectado ao chat com sucesso!', false);
            // Só agora esconde login e mostra chat
            userInput.style.display = 'none';
            document.getElementById('login-button').style.display = 'none';
            document.getElementById('message-input').style.display = 'block';
            document.getElementById('send-button').style.display = 'inline-block';
            setupWebSocketHandlers();
        };

        ws.onerror = (error) => {
            console.error('Erro na conexão WS:', error);
            updateStatus('Erro ao conectar ao chat. Verifique o token ou servidor.', true);
            ws = null; // Reset para tentar novamente
        };

        ws.onclose = (event) => {
            console.log('Desconectado:', event.code, event.reason);
            updateStatus('Desconectado do chat. Recarregue a página para reconectar.', true);
            ws = null;
                        // Opcional: Mostra de volta o login se desconectar
                        // userInput.style.display = 'block';
                        // document.getElementById('login-button').style.display = 'block';
                        // document.getElementById('message-input').style.display = 'none';
                        // document.getElementById('send-button').style.display = 'none';
            };
        } else {
            updateStatus(`Erro no login: ${data.error || 'Desconhecido'}`, true);
        }
    } catch (err) {
        updateStatus(`Erro de conexão: ${err.message}`, true);
    }
});

function setupWebSocketHandlers() {
    ws.onmessage = (event) => {
        const data = JSON.parse(event.data);
        const chatWindow = document.getElementById('chat-window');
        const messageElement = document.createElement('div');
        messageElement.classList.add('message');
        messageElement.innerHTML = `<strong>${data.user}:</strong> ${data.message}`;
        chatWindow.appendChild(messageElement);
        chatWindow.scrollTop = chatWindow.scrollHeight;
    };

    document.getElementById('send-button').addEventListener('click', sendMessage);
    document.getElementById('message-input').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') sendMessage();
    });
}

function sendMessage() {

    const messageInput = document.getElementById('message-input');
    const message = messageInput.value.trim();
    if (!message || !ws || ws.readyState !== WebSocket.OPEN) {
        updateStatus('Não conectado ao chat. Faça login novamente.', true);
        return;
    }

    ws.send(JSON.stringify({ message: message }));
    messageInput.value = '';
}