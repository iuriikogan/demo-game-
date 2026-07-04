import 'package:flutter/material.dart';
import '../services/api_service.dart';

class CardsView extends StatefulWidget {
  final ApiService apiService;
  const CardsView({super.key, required this.apiService});

  @override
  State<CardsView> createState() => _CardsViewState();
}

class _CardsViewState extends State<CardsView> {
  String _gameType = 'blackjack';
  final _handController = TextEditingController(text: '10, 6');
  final _dealerController = TextEditingController(text: '7');
  String _baccaratBet = 'banker';

  Map<String, dynamic>? _result;
  bool _isLoading = false;
  String? _error;

  Future<void> _calculate() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });

    try {
      final handList = _handController.text.split(',').map((e) => e.trim()).where((e) => e.isNotEmpty).toList();

      final res = await widget.apiService.analyzeCardGame(
        gameType: _gameType,
        playerHand: _gameType == 'blackjack' ? handList : null,
        dealerUpCard: _gameType == 'blackjack' ? _dealerController.text : null,
        baccaratBet: _gameType == 'baccarat' ? _baccaratBet : null,
      );

      setState(() {
        _result = res;
      });
    } catch (e) {
      setState(() {
        _error = e.toString().replaceAll('Exception: ', '');
      });
    } finally {
      setState(() {
        _isLoading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16.0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SegmentedButton<String>(
                    segments: const [
                      ButtonSegment(value: 'blackjack', label: Text('Blackjack')),
                      ButtonSegment(value: 'baccarat', label: Text('Baccarat')),
                    ],
                    selected: {_gameType},
                    onSelectionChanged: (set) {
                      setState(() {
                        _gameType = set.first;
                        _result = null;
                        _error = null;
                      });
                    },
                  ),
                  const SizedBox(height: 16),
                  if (_gameType == 'blackjack') ...[
                    TextField(
                      controller: _handController,
                      decoration: const InputDecoration(labelText: 'Mâna Jucǎtor (ex. 10, 6)', border: OutlineInputBorder()),
                    ),
                    const SizedBox(height: 10),
                    TextField(
                      controller: _dealerController,
                      decoration: const InputDecoration(labelText: 'Carte Dealer (ex. 7)', border: OutlineInputBorder()),
                    ),
                  ] else ...[
                    DropdownButtonFormField<String>(
                      value: _baccaratBet,
                      decoration: const InputDecoration(labelText: 'Pariu Intenționat Baccarat', border: OutlineInputBorder()),
                      items: const [
                        DropdownMenuItem(value: 'banker', child: Text('Banker (Banca)')),
                        DropdownMenuItem(value: 'player', child: Text('Player (Jucǎtor)')),
                        DropdownMenuItem(value: 'tie', child: Text('Tie (Egalitate)')),
                      ],
                      onChanged: (val) => setState(() => _baccaratBet = val!),
                    ),
                  ],
                  const SizedBox(height: 16),
                  ElevatedButton(
                    style: ElevatedButton.styleFrom(
                      backgroundColor: const Color(0xFFF59E0B),
                      foregroundColor: Colors.black,
                      minimumSize: const Size.fromHeight(48),
                    ),
                    onPressed: _isLoading ? null : _calculate,
                    child: _isLoading
                        ? const CircularProgressIndicator(color: Colors.black)
                        : const Text('Aflǎ Decizia Optimǎ', style: TextStyle(fontWeight: FontWeight.bold)),
                  ),
                ],
              ),
            ),
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 12.0),
              child: Container(
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(color: Colors.red.withOpacity(0.2), borderRadius: BorderRadius.circular(8)),
                child: Text('⚠️ $_error', style: const TextStyle(color: Colors.red, fontWeight: FontWeight.bold)),
              ),
            ),
          if (_result != null) ...[
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16.0),
                child: Column(
                  children: [
                    Container(
                      padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 24),
                      decoration: BoxDecoration(color: const Color(0xFFF59E0B), borderRadius: BorderRadius.circular(8)),
                      child: Text(
                        _result!['analysis']['recommended_action'] ?? '',
                        style: const TextStyle(fontSize: 24, fontWeight: FontWeight.bold, color: Colors.black),
                      ),
                    ),
                    const SizedBox(height: 12),
                    Text(_result!['ai_advice'] ?? ''),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
