import axios from "axios";

const instance = axios.create({
	baseURL: __API_URL__,
	timeout: 1000 * 5
});

// Convert backend-relative paths to absolute URLs based on axios baseURL.
// Handles:
// - Absolute URLs and data URIs (returned as-is)
// - Paths starting with '/' (prepend baseURL)
// - Bare relative paths like "media/abc.png" (normalize to '/media/abc.png' then prepend baseURL)
export const makeFullUrl = (p) => {
	if (!p || typeof p !== 'string') return p;
	if (p.startsWith('http') || p.startsWith('data:')) return p;
	const base = (instance && instance.defaults && instance.defaults.baseURL) ? String(instance.defaults.baseURL).replace(/\/$/, '') : '';
	const normalized = p.startsWith('/') ? p : `/${p}`;
	return `${base}${normalized}`;
};

// Helper to set the Authorization header with the user identifier
const setAuthHeader = (userId) => {
	instance.defaults.headers = instance.defaults.headers || {};
	instance.defaults.headers.common = instance.defaults.headers.common || {};
	instance.defaults.headers.common['Authorization'] = `${userId}`;
};

// Login / Create user method
export const doLogin = async (username) => {
	try {
		const response = await instance.post('/session', { name: username });
		// backend returns { "identifier": "<id>" }
		const identifier = response?.data?.identifier || response?.data?.id;
		if (!identifier) throw new Error('Invalid login response, missing identifier');

		// persist and set header for subsequent requests
		try {
			localStorage.setItem('authorization', identifier);
			localStorage.setItem('userId', identifier);
			localStorage.setItem('username', username || '');
		} catch (e) {
			// ignore storage errors
		}
		setAuthHeader(identifier);
		return identifier;
	} catch (error) {
		// Detailed logging to help diagnose login failures in the browser console
		console.error('Login error:', error);
		if (error && error.response) {
			console.error('Login response status:', error.response.status);
			console.error('Login response data:', error.response.data);
		}
		throw error;
	}
};
  
  // Get all conversations for the logged-in user
export const getMyConversations = async (userId, options = {}) => {
	setAuthHeader(userId);
	try {
		// options can contain pageToken, pageSize or other query params
		const response = await instance.get('/conversations', { params: options });
		// server responds with { conversations: [...] }
		const convs = response?.data?.conversations || [];
		// Map server conversation shape to frontend-friendly shape expected by components
		const mapped = convs.map(c => ({
			// backend uses 'id' for conversation id
			conversationId: c.id || c.conversationId || null,
			// keep kind/type
			kind: c.kind || c.type || null,
			// title -> name in frontend
			name: c.title || c.name || 'Conversation',
			photoUrl: c.photoUrl || c.photo || null,
			lastMessage: {
				preview: c.lastSnippet || c.lastMessage || '',
				timestamp: c.lastMessageAt || c.lastMessageAt || null,
			},
			unreadCount: c.unreadCount || 0,
		}));

		// Drop empty directs only when they have no preview and no timestamp (cleared); keep groups always
		const filtered = mapped.filter(c => {
			const preview = (c.lastMessage?.preview || '').trim();
			const ts = c.lastMessage?.timestamp;
			if ((c.kind === 'group') || (c.type === 'group')) return true;
			// keep if has preview or has a timestamp (newly created direct with empty preview)
			return preview.length > 0 || !!ts;
		});

		// For direct conversations without a title, try to fetch a recent message to derive the partner's name.
		const needsName = filtered.filter(c => (c.kind === 'direct' || c.kind === 'direct') && (!c.name || c.name === 'Conversation' || c.name.trim() === ''));
		if (needsName.length > 0) {
			// fetch messages for these conversations in parallel
			await Promise.all(needsName.map(async (c) => {
				try {
					const resp = await instance.get(`/conversations/${c.conversationId}`);
					const msgs = resp?.data?.messages || [];
					// find most recent sender that's not the current user
					for (let i = msgs.length - 1; i >= 0; i--) {
						const m = msgs[i];
						const sid = m.senderId || (m.sender && m.sender.userId) || null;
						if (!sid) continue;
						const numericSid = String(sid).replace(/^u_/, '');
						const cur = String(userId).replace(/^u_/, '');
						if (numericSid !== cur) {
							c.name = (m.senderName || (m.sender && m.sender.name) || c.name || 'Conversation');
							break;
						}
					}
				} catch (err) {
					// ignore errors and keep existing name
					console.warn('Could not derive name for conversation', c.conversationId, err);
				}
			}));
		}

		// For group conversations, enrich with last sender name for the preview
		const groupsWithPreview = filtered.filter(c => (c.kind === 'group' || c.type === 'group'));
		if (groupsWithPreview.length > 0) {
			await Promise.all(groupsWithPreview.map(async (c) => {
				try {
					const resp = await instance.get(`/conversations/${c.conversationId}`, { params: { limit: 1 } });
					const msgs = resp?.data?.messages || [];
					const last = msgs.length > 0 ? msgs[msgs.length - 1] : null;
					if (last) {
						c.lastMessage = c.lastMessage || {};
						c.lastMessage.senderName = last.senderName || (last.sender && last.sender.name) || null;
						// if preview empty but message has text, fill it for display
						if (!c.lastMessage.preview && (last.text || last.preview)) {
							c.lastMessage.preview = last.text || last.preview;
						}
					}
				} catch (err) {
					console.warn('Could not fetch last sender for group', c.conversationId, err);
				}
			}));
		}
		return filtered;
	} catch (error) {
		console.error('Error fetching conversations:', error);
		throw error;
	}
};
  
  // Get a specific conversation by ID
export const getConversation = async (userId, conversationId, params = {}) => {
	setAuthHeader(userId);
	try {
		const response = await instance.get(`/conversations/${conversationId}`, { params });
		// server returns { messages: [...] }
		const msgs = response?.data?.messages || [];
		// map server message shape to frontend expected shape used by Message.vue
		const mapped = msgs.map(m => ({
			id: m.id || m.messageId || null,
			conversationId: m.conversationId || null,
			text: m.text || m.preview || '',
			mediaUrl: m.mediaUrl || m.media_url || null,
			photo: m.photo || null,
			timestamp: m.sentAt || m.timestamp || null,
			status: m.status || 'sent',
			sender: {
				userId: m.senderId || null,
				name: m.senderName || m.sender?.name || null,
			},
			replyToMessageId: m.replyToMessageId || m.replyTo || m.replyToMessageID || null,
			forwardedFromMessageId: m.forwardedFromMessageId || m.forwardedFrom || null,
			// map reactions/comments if present
			comments: Array.isArray(m.reactions) ? m.reactions.map(r => ({
				commentId: r.id || r.reactionId || null,
				content: r.emoji || r.content || null,
				sender: { userId: r.userId || r.user?.userId || null, name: r.userName || r.user?.name || null }
			})) : (m.comments || []),
			// derive type for reply/forward to help UI
			type: m.replyToMessageId || m.replyTo ? 'reply' : (m.forwardedFromMessageId || m.forwardedFrom ? 'forward' : 'normal'),
		}));
		return { messages: mapped };
	} catch (error) {
		console.error('Error fetching conversation:', error);
		throw error;
	}
};

// Retrieve messages of a conversation (supports limit & before)
export const getConversationMessages = async (userId, conversationId, options = {}) => {
	setAuthHeader(userId);
	try {
		const response = await instance.get(`/conversations/${conversationId}/messages`, { params: options });
		return response?.data?.messages || response?.data || [];
	} catch (error) {
		console.error('Error fetching conversation messages:', error);
		throw error;
	}
};
  
	// Send a message (text or photo) to a conversation. For media, you can pass a File/Blob or an object { file, caption }.
	export const sendMessage = async (userId, conversationId, messageContent) => {
		setAuthHeader(userId);
		try {
			// handle media payloads (File/Blob or { file, caption })
			const isMediaObject = messageContent && typeof messageContent === 'object' && messageContent.file && (messageContent.file instanceof File || messageContent.file instanceof Blob);
			const isFile = messageContent && (messageContent instanceof File || messageContent instanceof Blob);
			if (isMediaObject || isFile) {
				const file = isMediaObject ? messageContent.file : messageContent;
				const caption = isMediaObject ? messageContent.caption : undefined;
				const formData = new FormData();
				// detect kind from mime type
				let kind = 'photo';
				if (file.type && file.type.includes('gif')) kind = 'gif';
				formData.append('kind', kind);
				formData.append('file', file);
				if (caption && String(caption).trim() !== '') {
					formData.append('caption', caption);
				}
				const response = await instance.post(`/conversations/${conversationId}/messages`, formData, { headers: { 'Content-Type': 'multipart/form-data' } });
				return response.data;
			}

			// otherwise send JSON for text messages
			const response = await instance.post(`/conversations/${conversationId}/messages`, { kind: 'text', text: messageContent });

		return response.data;
		} catch (error) {
			console.error("Error sending message:", error);
			throw error;
		}
	};

  
  // Forward a message to another conversation
  export const forwardMessage = async (userId, conversationId, messageId, targetConversationId) => {
	  setAuthHeader(userId);
	  try {
			// backend expects targetConversationId in the body
			const response = await instance.post(`/messages/${messageId}/forward`, {
				targetConversationId: targetConversationId,
			});
		return response.data;
	  } catch (error) {
		console.error('Error forwarding message:', error);
		throw error;
	  }
	};

	// Reply to a specific message in a conversation (text or photo). For media, pass File/Blob or { file, caption }.
	export const replyMessage = async (userId, conversationId, messageId, replyContent) => {
		setAuthHeader(userId);
		try {
			const isMediaObject = replyContent && typeof replyContent === 'object' && replyContent.file && (replyContent.file instanceof File || replyContent.file instanceof Blob);
			const isFile = replyContent && (replyContent instanceof File || replyContent instanceof Blob);
			// If replyContent is a media payload, send multipart with file + replyToMessageId and optional caption
			if (isMediaObject || isFile) {
				const file = isMediaObject ? replyContent.file : replyContent;
				const caption = isMediaObject ? replyContent.caption : undefined;
				const formData = new FormData();
				let kind = 'photo';
				if (file.type && file.type.includes('gif')) kind = 'gif';
				formData.append('kind', kind);
				formData.append('file', file);
				if (caption && String(caption).trim() !== '') {
					formData.append('caption', caption);
				}
				formData.append('replyToMessageId', messageId);
				const response = await instance.post(`/conversations/${conversationId}/messages`, formData, { headers: { 'Content-Type': 'multipart/form-data' } });
				return response.data;
			}

			// otherwise send JSON text reply
			const response = await instance.post(`/conversations/${conversationId}/messages`, { kind: 'text', text: replyContent, replyToMessageId: messageId });

		return response.data;
		} catch (error) {
			console.error("Error replying to message:", error);
			throw error;
		}
	};
	
	// Comment on a message (react with an emoticon)
	export const commentMessage = async (userId, conversationId, messageId, comment) => {
	  setAuthHeader(userId);
	  try {
		// API: POST /messages/{messageId}/reactions
		const response = await instance.post(`/messages/${messageId}/reactions`, {
		  emoji: comment,
		});
		return response.data;
	  } catch (error) {
		console.error('Error commenting on message:', error);
		throw error;
	  }
	};
	
	// Uncomment (remove a comment) from a message
	export const uncommentMessage = async (userId, conversationId, messageId, commentId) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.delete(`/messages/${messageId}/reactions/${commentId}`);
		return response.data;
	  } catch (error) {
		console.error('Error removing comment:', error);
		throw error;
	  }
	};
	
	// Delete a message from a conversation
	export const deleteMessage = async (userId, conversationId, messageId) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.delete(`/messages/${messageId}`);
		return response.data;
	  } catch (error) {
		console.error('Error deleting message:', error);
		throw error;
	  }
	};
	
	// Add a user to a group
	export const addToGroup = async (userId, groupId, usernameToAdd) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.post(`/conversations/${groupId}/members`, {
		  usernames: [usernameToAdd],
		});
		return response.data;
	  } catch (error) {
		console.error('Error adding user to group:', error);
		throw error;
	  }
	};
	
	// Leave a group
	export const leaveGroup = async (userId, groupId) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.delete(`/conversations/${groupId}/members/me`);
		return response.data;
	  } catch (error) {
		console.error('Error leaving group:', error);
		throw error;
	  }
	};
	
	// Set a new group name
	export const setGroupName = async (userId, groupId, newName) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.put(`/conversations/${groupId}/name`, {
		  name: newName,
		});
		return response.data;
	  } catch (error) {
		console.error('Error setting group name:', error);
		throw error;
	  }
	};
	
	// Set a new group photo
	export const setGroupPhoto = async (userId, groupId, photo) => {
		setAuthHeader(userId);
		
		// Create a FormData object
		const formData = new FormData();
		formData.append('file', photo);
		
		try {
		  const response = await instance.put(`/conversations/${groupId}/photo`, formData, {
		    headers: { 'Content-Type': 'multipart/form-data' },
		  });
		  return response.data;
		} catch (error) {
		  console.error('Error setting group photo:', error);
		  throw error;
		}
	};
	
	// Set a new user photo
	export const setMyPhoto = async (userId, photo) => {
		setAuthHeader(userId);
		
		// Create a FormData object
		const formData = new FormData();
		formData.append('file', photo);
		
		try {
			const response = await instance.put(`/me/photo`, formData, {
			  headers: { 'Content-Type': 'multipart/form-data' },
			});
			return response.data;
		} catch (error) {
			console.error('Error setting profile photo:', error);
			throw error;
		}
	};
	
	// Set the user's username
	export const setMyUserName = async (userId, newUsername) => {
	  setAuthHeader(userId);
	  try {
		const response = await instance.put(`/me/name`, { name: newUsername });
		return response.data;
	  } catch (error) {
		console.error('Error updating username:', error);
		throw error;
	  }
	};

	// Search users by username (returns array of users mapped to frontend shape)
	export const searchUsers = async (userId, username) => {
		// if empty query, return empty array to avoid API validation errors
		if (!username || username.trim().length === 0) return [];

		setAuthHeader(userId);
		try {
			const response = await instance.get('/users', { params: { q: username, limit: 10 } });
			const users = response?.data?.users || [];

			// map backend user shape { id, name, photoUrl } to frontend expected { userId, name, photoUrl }
			const mapped = users.map(u => ({
				userId: u.id || u.userId || null,
				name: u.name || u.username || '',
				photoUrl: u.photoUrl || u.photo || null,
				// keep legacy 'photo' field null (components may still read it)
				photo: null,
			}));

			return mapped;
		} catch (error) {
			console.error('Error searching users:', error);
			throw error;
		}
	};
  
	// Add a conversation between two users
	export const addConversation = async (userId, targetOrData, kind) => {
		setAuthHeader(userId);
		try {
			// kind === 'direct' -> targetOrData is targetUserId (e.g. 'u_123')
			if (kind === 'direct') {
				const response = await instance.post('/conversations', { kind: 'direct', targetUserId: targetOrData });
				return response.data;
			}

			// kind === 'group' -> targetOrData is an object { groupName, memberUserIds }
			if (kind === 'group') {
				const response = await instance.post('/conversations', { kind: 'group', groupName: targetOrData.groupName, memberUserIds: targetOrData.memberUserIds });
				return response.data;
			}

			// fallback: try to create direct by username if provided
			const response = await instance.post('/conversations', { kind: 'direct', targetUserId: targetOrData });
			return response.data;
		} catch (error) {
			console.error('Error adding conversation:', error);
			throw error;
		}
	};

	// Get full group details (name, members, photo, metadata)
	export const getGroup = async (userId, groupId) => {
		setAuthHeader(userId);
		try {
			const response = await instance.get(`/conversations/${groupId}/group`);
			return response.data;
		} catch (error) {
			console.error('Error fetching group details:', error);
			throw error;
		}
	};

export default instance;