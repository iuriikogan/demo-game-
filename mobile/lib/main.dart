import 'package:flutter/material.dart';
import 'services/api_service.dart';
import 'views/odds_view.dart';
import 'views/cards_view.dart';
import 'views/chat_view.dart';

void main() {
  runApp(const PacaneleGPTApp());
}

class PacaneleGPTApp extends StatefulWidget {
  const PacaneleGPTApp({super.key});

  @override
  State<PacaneleGPTApp> createState() => _PacaneleGPTAppState();
}

class _PacaneleGPTAppState extends State<PacaneleGPTApp> {
  final ApiService apiService = ApiService();
  int _currentIndex = 0;

  void _toggleTier() {
    setState(() {
      apiService.userTier = apiService.userTier == 'basic' ? 'pro' : 'basic';
    });
  }

  @override
  Widget build(BuildContext context) {
    final screens = [
      OddsView(apiService: apiService),
      CardsView(apiService: apiService),
      ChatView(apiService: apiService),
    ];

    return MaterialApp(
      title: 'pacaneleGPT Mobile',
      debugShowCheckedModeBanner: false,
      theme: ThemeData.dark().copyWith(
        scaffoldBackgroundColor: const Color(0xFF0F172A),
        cardColor: const Color(0xFF1E293B),
        colorScheme: const ColorScheme.dark(
          primary: Color(0xFFF59E0B),
          secondary: Color(0xFF10B981),
        ),
      ),
      home: Scaffold(
        appBar: AppBar(
          backgroundColor: const Color(0xFF1E293B),
          title: const Text('🎰 pacaneleGPT', style: TextStyle(color: Color(0xFFF59E0B), fontWeight: FontWeight.bold)),
          actions: [
            Padding(
              padding: const EdgeInsets.only(right: 8.0),
              child: ActionChip(
                backgroundColor: const Color(0xFF0F172A),
                avatar: Icon(
                  apiService.userTier == 'pro' ? Icons.star : Icons.person,
                  color: const Color(0xFFF59E0B),
                  size: 16,
                ),
                label: Text(
                  apiService.userTier.toUpperCase(),
                  style: TextStyle(
                    color: apiService.userTier == 'pro' ? const Color(0xFFF59E0B) : Colors.white,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                onPressed: _toggleTier,
              ),
            ),
          ],
        ),
        body: IndexedStack(
          index: _currentIndex,
          children: screens,
        ),
        bottomNavigationBar: BottomNavigationBar(
          currentIndex: _currentIndex,
          backgroundColor: const Color(0xFF1E293B),
          selectedItemColor: const Color(0xFFF59E0B),
          unselectedItemColor: Colors.grey,
          onTap: (index) => setState(() => _currentIndex = index),
          items: const [
            BottomNavigationBarItem(icon: Icon(Icons.sports_soccer), label: 'Pariuri'),
            BottomNavigationBarItem(icon: Icon(Icons.casino), label: 'Cǎrți'),
            BottomNavigationBarItem(icon: Icon(Icons.chat_bubble), label: 'AI Asistent'),
          ],
        ),
      ),
    );
  }
}
