import 'dart:typed_data';
import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import '../services/api_service.dart';

class ChatView extends StatefulWidget {
  final ApiService apiService;
  const ChatView({super.key, required this.apiService});

  @override
  State<ChatView> createState() => _ChatViewState();
}

class _ChatViewState extends State<ChatView> {
  final List<Map<String, String>> _messages = [
    {'sender': 'bot', 'text': 'Salut! Sunt pacaneleGPT. Cu ce te pot ajuta azi la cazinou sau agenție?'}
  ];
  final _inputController = TextEditingController();
  final ImagePicker _picker = ImagePicker();
  bool _isLoading = false;

  Future<void> _sendMessage() async {
    final text = _inputController.text.trim();
    if (text.isEmpty) return;

    setState(() {
      _messages.add({'sender': 'user', 'text': text});
      _messages.add({'sender': 'bot', 'text': 'Se proceseazǎ de cǎtre Gemini 3.1...'});
      _inputController.clear();
      _isLoading = true;
    });

    try {
      final reply = await widget.apiService.chat(prompt: text);
      setState(() {
        _messages.last['text'] = reply;
      });
    } catch (e) {
      setState(() {
        _messages.last['text'] = 'Eroare: $e';
      });
    } finally {
      setState(() {
        _isLoading = false;
      });
    }
  }

  Future<void> _takePhoto() async {
    try {
      final XFile? photo = await _picker.pickImage(source: ImageSource.camera, imageQuality: 85);
      if (photo == null) return;

      final Uint8List bytes = await photo.readAsBytes();

      setState(() {
        _messages.add({'sender': 'user', 'text': '📸 [Pozǎ trimisǎ: ${photo.name}]'});
        _messages.add({'sender': 'bot', 'text': 'Se analizeazǎ pozǎ de la cazinou cu Gemini 3.1 Vision...'});
        _isLoading = true;
      });

      final mimeType = photo.mimeType ?? 'image/jpeg';
      final analysis = await widget.apiService.analyzeBoardImage(bytes, mimeType);

      setState(() {
        _messages.last['text'] = analysis;
      });
    } catch (e) {
      setState(() {
        _messages.last['text'] = 'Eroare scanare pozǎ: ${e.toString().replaceAll('Exception: ', '')}';
      });
    } finally {
      setState(() {
        _isLoading = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Container(
          color: const Color(0xFF1E293B),
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                widget.apiService.userTier == 'basic'
                    ? '📷 Poze Sesiune: ${widget.apiService.sessionPhotoCount}/3'
                    : '📷 Poze: Nelimitat (PRO)',
                style: const TextStyle(fontWeight: FontWeight.bold, color: Color(0xFF3B82F6)),
              ),
              ElevatedButton.icon(
                style: ElevatedButton.styleFrom(
                  backgroundColor: const Color(0xFFF59E0B),
                  foregroundColor: Colors.black,
                ),
                onPressed: _isLoading ? null : _takePhoto,
                icon: const Icon(Icons.camera_alt, size: 18),
                label: const Text('Pozǎ Tablǎ', style: TextStyle(fontWeight: FontWeight.bold)),
              ),
            ],
          ),
        ),
        Expanded(
          child: ListView.builder(
            padding: const EdgeInsets.all(16),
            itemCount: _messages.length,
            itemBuilder: (context, index) {
              final msg = _messages[index];
              final isUser = msg['sender'] == 'user';
              return Align(
                alignment: isUser ? Alignment.centerRight : Alignment.centerLeft,
                child: Container(
                  margin: const EdgeInsets.only(bottom: 12),
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: isUser ? const Color(0xFFF59E0B) : const Color(0xFF1E293B),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Text(
                    msg['text']!,
                    style: TextStyle(
                      color: isUser ? Colors.black : Colors.white,
                      fontWeight: isUser ? FontWeight.bold : FontWeight.normal,
                    ),
                  ),
                ),
              );
            },
          ),
        ),
        Padding(
          padding: const EdgeInsets.all(12.0),
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _inputController,
                  decoration: const InputDecoration(
                    hintText: 'Scrie o întrebare pentru pacaneleGPT...',
                    border: OutlineInputBorder(),
                  ),
                  onSubmitted: (_) => _sendMessage(),
                ),
              ),
              const SizedBox(width: 8),
              IconButton(
                icon: const Icon(Icons.send, color: Color(0xFFF59E0B)),
                onPressed: _sendMessage,
              ),
            ],
          ),
        ),
      ],
    );
  }
}
