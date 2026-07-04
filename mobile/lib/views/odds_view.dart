import 'package:flutter/material.dart';
import '../services/api_service.dart';

class OddsView extends StatefulWidget {
  final ApiService apiService;
  const OddsView({super.key, required this.apiService});

  @override
  State<OddsView> createState() => _OddsViewState();
}

class _OddsViewState extends State<OddsView> {
  final _matchController = TextEditingController(text: 'FCSB vs CFR Cluj');
  final _oddsController = TextEditingController(text: '2.10');
  final _probController = TextEditingController(text: '55');
  final _stakeController = TextEditingController(text: '100');
  String _sport = 'Fotbal';
  String _betType = '1X2';

  Map<String, dynamic>? _result;
  bool _isLoading = false;
  String? _error;

  Future<void> _calculate() async {
    setState(() {
      _isLoading = true;
      _error = null;
    });

    try {
      final odds = double.parse(_oddsController.text);
      final prob = double.parse(_probController.text) / 100.0;
      final stake = double.parse(_stakeController.text);

      final res = await widget.apiService.analyzeSportsOdds(
        matchName: _matchController.text,
        sport: _sport,
        betType: _betType,
        decimalOdds: odds,
        estimatedProb: prob,
        stakeAmount: stake,
      );

      setState(() {
        _result = res;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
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
                  const Text('Calculat Cota & Expected Value (EV)',
                      style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold, color: Color(0xFFF59E0B))),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _matchController,
                    decoration: const InputDecoration(labelText: 'Meci / Eveniment', border: OutlineInputBorder()),
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          controller: _oddsController,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(labelText: 'Cota', border: OutlineInputBorder()),
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: TextField(
                          controller: _probController,
                          keyboardType: TextInputType.number,
                          decoration: const InputDecoration(labelText: 'Probabil (%)', border: OutlineInputBorder()),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _stakeController,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(labelText: 'Mizǎ (RON)', border: OutlineInputBorder()),
                  ),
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
                        : const Text('Calculeazǎ Cota & EV', style: TextStyle(fontWeight: FontWeight.bold)),
                  ),
                ],
              ),
            ),
          ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.only(top: 12.0),
              child: Text(_error!, style: const TextStyle(color: Colors.red)),
            ),
          if (_result != null) ...[
            const SizedBox(height: 16),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16.0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('EV: ${((_result!['analysis']['expected_value'] ?? 0.0) * 100).toStringAsFixed(2)}%',
                        style: TextStyle(
                            fontSize: 20,
                            fontWeight: FontWeight.bold,
                            color: (_result!['analysis']['is_value_bet'] ?? false) ? Colors.green : Colors.red)),
                    const SizedBox(height: 8),
                    Text('Recomandare Gemini 3.1: ${_result!['ai_insight'] ?? ''}'),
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
