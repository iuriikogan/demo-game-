const API_BASE = ''; // Same domain when served from Go backend

let currentCardGame = 'blackjack';
let userTier = 'basic';
let sessionPhotoCount = 0;

function toggleTier() {
    userTier = userTier === 'basic' ? 'pro' : 'basic';
    const tierNameEl = document.getElementById('tier-name');
    const tierBtn = document.querySelector('.tier-toggle-btn');

    tierNameEl.innerText = userTier.toUpperCase();
    if (userTier === 'pro') {
        tierBtn.classList.add('tier-pro');
        document.getElementById('photo-counter-badge').innerText = '📷 Poze: Nelimitat (PRO)';
    } else {
        tierBtn.classList.remove('tier-pro');
        document.getElementById('photo-counter-badge').innerText = `📷 Poze: ${sessionPhotoCount}/3`;
    }
}

function updatePhotoBadge() {
    if (userTier === 'basic') {
        document.getElementById('photo-counter-badge').innerText = `📷 Poze: ${sessionPhotoCount}/3`;
    }
}

function triggerCameraUpload() {
    if (userTier === 'basic' && sessionPhotoCount >= 3) {
        alert('⚠️ Limită atinsă: Contul Basic permite maxim 3 poze de tablă pe sesiune. Schimbă la PRO pentru acces nelimitat!');
        return;
    }
    document.getElementById('camera-upload-input').click();
}

function switchTab(tabName) {
    document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
    document.querySelectorAll('.tab-content').forEach(content => content.classList.remove('active'));

    if (tabName === 'sports') {
        document.querySelectorAll('.tab-btn')[0].classList.add('active');
        document.getElementById('tab-sports').classList.add('active');
    } else if (tabName === 'cards') {
        document.querySelectorAll('.tab-btn')[1].classList.add('active');
        document.getElementById('tab-cards').classList.add('active');
    } else if (tabName === 'chat') {
        document.querySelectorAll('.tab-btn')[2].classList.add('active');
        document.getElementById('tab-chat').classList.add('active');
    }
}

function setCardGame(game) {
    currentCardGame = game;
    if (game === 'blackjack') {
        document.getElementById('btn-bj').classList.add('active');
        document.getElementById('btn-bac').classList.remove('active');
        document.getElementById('bj-inputs').classList.remove('hidden');
        document.getElementById('bac-inputs').classList.add('hidden');
    } else {
        document.getElementById('btn-bj').classList.remove('active');
        document.getElementById('btn-bac').classList.add('active');
        document.getElementById('bj-inputs').classList.add('hidden');
        document.getElementById('bac-inputs').classList.remove('hidden');
    }
}

async function calculateSportsOdds(event) {
    event.preventDefault();
    const resultsCard = document.getElementById('sports-results');
    resultsCard.classList.remove('hidden');
    document.getElementById('res-ai-insight').innerText = 'Se calculeazǎ cota și analiza AI...';

    const matchName = document.getElementById('match-name').value;
    const sport = document.getElementById('sport').value;
    const betType = document.getElementById('bet-type').value;
    const decimalOdds = parseFloat(document.getElementById('decimal-odds').value);
    const estimatedProb = parseFloat(document.getElementById('estimated-prob').value) / 100.0;
    const stakeAmount = parseFloat(document.getElementById('stake-amount').value);

    try {
        const response = await fetch(`${API_BASE}/api/v1/odds/sports`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                match_name: matchName,
                sport: sport,
                bet_type: betType,
                decimal_odds: decimalOdds,
                estimated_prob: estimatedProb,
                stake_amount: stakeAmount
            })
        });

        if (!response.ok) throw new Error('Eroare API la calculul cotei.');

        const data = await response.json();
        const a = data.analysis;

        document.getElementById('res-implied-prob').innerText = `${(a.implied_probability * 100).toFixed(2)}%`;
        document.getElementById('res-ev').innerText = `${(a.expected_value * 100).toFixed(2)}%`;
        document.getElementById('res-ev').style.color = a.expected_value > 0 ? '#10b981' : '#ef4444';
        document.getElementById('res-kelly').innerText = `${(a.kelly_fraction * 100).toFixed(1)}%`;
        document.getElementById('res-payout').innerText = `${a.total_potential_payout} RON`;

        const tagVal = document.getElementById('tag-value-bet');
        if (a.is_value_bet) {
            tagVal.innerText = '✓ VALUE BET DETECTAT';
            tagVal.className = 'tag tag-val-true';
        } else {
            tagVal.innerText = '✗ FĂRĂ VALUE';
            tagVal.className = 'tag tag-val-false';
        }

        document.getElementById('tag-risk').innerText = `Risc: ${a.risk_rating}`;
        document.getElementById('res-ai-insight').innerText = data.ai_insight;

    } catch (err) {
        document.getElementById('res-ai-insight').innerText = `Eroare: ${err.message}`;
    }
}

async function calculateCardStrategy(event) {
    event.preventDefault();
    const resultsCard = document.getElementById('card-results');
    resultsCard.classList.remove('hidden');
    document.getElementById('res-card-ai').innerText = 'Se calculeazǎ decizia optimǎ...';

    let payload = { game_type: currentCardGame };

    if (currentCardGame === 'blackjack') {
        const handRaw = document.getElementById('bj-hand').value;
        const handArray = handRaw.split(',').map(s => s.trim()).filter(s => s.length > 0);
        const dealerCard = document.getElementById('bj-dealer').value.trim();
        const trueCount = parseFloat(document.getElementById('bj-truecount').value) || 0.0;

        payload.player_hand = handArray;
        payload.dealer_up_card = dealerCard;
        payload.true_count = trueCount;
    } else {
        payload.baccarat_bet = document.getElementById('bac-bet').value;
    }

    try {
        const response = await fetch(`${API_BASE}/api/v1/strategy/card-game`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'X-User-Tier': userTier
            },
            body: JSON.stringify(payload)
        });

        if (response.status === 403) {
            const errData = await response.json();
            throw new Error(errData.message || 'Acces restricționat pentru Cont Basic.');
        }

        if (!response.ok) throw new Error('Eroare API la calculul strategiei.');

        const data = await response.json();
        const a = data.analysis;

        document.getElementById('res-action').innerText = a.recommended_action;
        document.getElementById('res-house-edge').innerText = `${(a.house_edge * 100).toFixed(2)}%`;
        document.getElementById('res-card-ev').innerText = `${(a.expected_return * 100).toFixed(2)}%`;
        document.getElementById('res-card-ai').innerText = data.ai_advice;

    } catch (err) {
        document.getElementById('res-card-ai').innerText = `Eroare: ${err.message}`;
    }
}

async function sendChatMessage(event) {
    event.preventDefault();
    const inputEl = document.getElementById('chat-input');
    const prompt = inputEl.value.trim();
    if (!prompt) return;

    const usePro = document.getElementById('pro-model-toggle').checked;
    const messagesContainer = document.getElementById('chat-messages');

    // Add user message
    const userMsg = document.createElement('div');
    userMsg.className = 'message user-message';
    userMsg.innerText = prompt;
    messagesContainer.appendChild(userMsg);

    inputEl.value = '';

    // Add bot loading message
    const botMsg = document.createElement('div');
    botMsg.className = 'message bot-message';
    botMsg.innerText = 'Se proceseazǎ de cǎtre pacaneleGPT (Gemini 3.1)...';
    messagesContainer.appendChild(botMsg);
    messagesContainer.scrollTop = messagesContainer.scrollHeight;

    try {
        const response = await fetch(`${API_BASE}/api/v1/assistant/chat`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                prompt: prompt,
                use_pro_model: usePro
            })
        });

        if (!response.ok) throw new Error('Eroare la raspunsul AI.');

        const data = await response.json();
        botMsg.innerText = data.answer;
    } catch (err) {
        botMsg.innerText = `Eroare: ${err.message}`;
    }

    messagesContainer.scrollTop = messagesContainer.scrollHeight;
}

async function handleBoardImageUpload(event) {
    const file = event.target.files[0];
    if (!file) return;

    switchTab('chat');
    const messagesContainer = document.getElementById('chat-messages');

    // Add user message with image indicator
    const userMsg = document.createElement('div');
    userMsg.className = 'message user-message';
    userMsg.innerText = `📸 [Pozǎ trimisǎ: ${file.name}]`;
    messagesContainer.appendChild(userMsg);

    // Add bot loading message
    const botMsg = document.createElement('div');
    botMsg.className = 'message bot-message';
    botMsg.innerText = 'Se analizeazǎ tabla / biletul de cǎtre Gemini 3.1 Vision...';
    messagesContainer.appendChild(botMsg);
    messagesContainer.scrollTop = messagesContainer.scrollHeight;

    const reader = new FileReader();
    reader.onload = async function(e) {
        const base64Data = e.target.result;

        try {
            const response = await fetch(`${API_BASE}/api/v1/vision/analyze`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-User-Tier': userTier,
                    'X-Session-Photos': sessionPhotoCount.toString()
                },
                body: JSON.stringify({
                    image_base64: base64Data,
                    mime_type: file.type || 'image/jpeg',
                    prompt: 'Analizeazǎ aceastǎ pozǎ de la cazinou / agenție de pariuri. Identificǎ cǎrțile, cota sau jocul și dǎ cea mai bunǎ decizie.'
                })
            });

            if (response.status === 403) {
                const errData = await response.json();
                throw new Error(errData.message || 'Limita de poze atinsă pentru Cont Basic.');
            }

            if (!response.ok) throw new Error('Eroare la procesarea imaginii.');

            sessionPhotoCount++;
            updatePhotoBadge();

            const data = await response.json();
            botMsg.innerText = data.analysis;
        } catch (err) {
            botMsg.innerText = `Eroare analiza imagine: ${err.message}`;
        }
        messagesContainer.scrollTop = messagesContainer.scrollHeight;
    };
    reader.readAsDataURL(file);
}
