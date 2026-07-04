import 'dart:convert';
import 'dart:typed_data';
import 'package:http/http.dart' as http;

class ApiService {
  final String baseUrl;
  String userTier;
  int sessionPhotoCount = 0;

  ApiService({this.baseUrl = 'http://localhost:8080', this.userTier = 'basic'});

  Map<String, String> get _headers => {
        'Content-Type': 'application/json',
        'X-User-Tier': userTier,
        'X-Session-Photos': sessionPhotoCount.toString(),
      };

  Future<Map<String, dynamic>> analyzeSportsOdds({
    required String matchName,
    required String sport,
    required String betType,
    required double decimalOdds,
    required double estimatedProb,
    required double stakeAmount,
  }) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/v1/odds/sports'),
      headers: _headers,
      body: jsonEncode({
        'match_name': matchName,
        'sport': sport,
        'bet_type': betType,
        'decimal_odds': decimalOdds,
        'estimated_prob': estimatedProb,
        'stake_amount': stakeAmount,
      }),
    );

    if (res.statusCode != 200) {
      throw Exception('Failed to calculate sports odds: ${res.body}');
    }
    return jsonDecode(res.body);
  }

  Future<Map<String, dynamic>> analyzeCardGame({
    required String gameType,
    List<String>? playerHand,
    String? dealerUpCard,
    double trueCount = 0.0,
    String? baccaratBet,
  }) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/v1/strategy/card-game'),
      headers: _headers,
      body: jsonEncode({
        'game_type': gameType,
        'player_hand': playerHand,
        'dealer_up_card': dealerUpCard,
        'true_count': trueCount,
        'baccarat_bet': baccaratBet,
      }),
    );

    final data = jsonDecode(res.body);
    if (res.statusCode == 403) {
      throw Exception(data['message'] ?? 'Restricted on Basic Tier');
    }
    if (res.statusCode != 200) {
      throw Exception('Failed to calculate card strategy: ${res.body}');
    }
    return data;
  }

  Future<String> chat({required String prompt, bool useProModel = false}) async {
    final res = await http.post(
      Uri.parse('$baseUrl/api/v1/assistant/chat'),
      headers: _headers,
      body: jsonEncode({
        'prompt': prompt,
        'use_pro_model': useProModel,
      }),
    );

    if (res.statusCode != 200) {
      throw Exception('Chat failed: ${res.body}');
    }
    final data = jsonDecode(res.body);
    return data['answer'] ?? '';
  }

  Future<String> analyzeBoardImage(Uint8List imageBytes, String mimeType) async {
    if (userTier == 'basic' && sessionPhotoCount >= 3) {
      throw Exception('Ai atins limita de 3 poze pe sesiune pentru Contul Basic. Treci la Pro pentru scanări nelimitate de tabelă!');
    }

    final base64Image = base64Encode(imageBytes);

    final res = await http.post(
      Uri.parse('$baseUrl/api/v1/vision/analyze'),
      headers: _headers,
      body: jsonEncode({
        'image_base64': base64Image,
        'mime_type': mimeType,
        'prompt': 'Analizeazǎ aceastǎ pozǎ de la cazinou / agenție de pariuri. Identificǎ cǎrțile, cota sau jocul și dǎ cea mai bunǎ decizie.',
      }),
    );

    final data = jsonDecode(res.body);
    if (res.statusCode == 403) {
      throw Exception(data['message'] ?? 'Limita de poze atinsă.');
    }
    if (res.statusCode != 200) {
      throw Exception('Vision analysis failed: ${res.body}');
    }

    sessionPhotoCount++;
    return data['analysis'] ?? '';
  }
}
