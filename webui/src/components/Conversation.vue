<template>
	<li
	  class="list-group-item list-group-item-action"
	  :class="{ active: isActive }"
	  @click="selectConversation"
	>
	  <div class="d-flex align-items-center">
			<!-- Profile Photo or Group Icon -->
			<img
			  v-if="conversation.photoUrl || conversation.photo"
			  :src="conversation.photoUrl ? makeFullUrl(conversation.photoUrl) : `data:image/png;base64,${conversation.photo}`"
			  alt="Profile Photo"
			  class="rounded-circle me-3"
			  style="width: 40px; height: 40px; object-fit: cover;"
			/>
		<i v-else class="bi bi-person-circle me-3" style="font-size: 30px;"></i>
		
		<div>
		  <!-- Conversation Name -->
		  <h5 class="mb-1">{{ conversation.name }}</h5>
		  <!-- Message Preview -->
		  <p class="mb-0 text-truncate">
			{{ getLastMessagePreview(conversation) }}
		  </p>
		  <!-- Timestamp of Latest Message -->
		  <small 
		 	:class="{ 'text-muted': !isActive, 'text-white': isActive }" 
		  >{{ formatTimestamp(conversation.lastMessage?.timestamp) }}</small>
		</div>
	  </div>
	</li>
  </template>
  
	<script>
	import { makeFullUrl } from "@/services/axios";

	export default {
	props: {
	  conversation: {
		type: Object,
		required: true,
	  },
	  isActive: {
		type: Boolean,
		default: false,
	  },
	},
	methods: {
	  makeFullUrl,
	  selectConversation() {
		this.$emit("select", this.conversation);
	  },
	  getLastMessagePreview(conversation) {
		if (conversation.lastMessage) {
			const lastMessage = conversation.lastMessage;
			const isGroup = conversation.kind === 'group' || conversation.type === 'group';
			const senderPrefix = isGroup && lastMessage.senderName ? `${lastMessage.senderName}: ` : '';
			// If there's no textual preview, decide what to show
			if (!lastMessage.preview) {
				// For groups with no messages, prefer a neutral placeholder
				if (isGroup) {
					return `${senderPrefix}No message yet`.trim();
				}
				// If we have a timestamp, assume it's a media (photo) message and show the photo placeholder.
				if (lastMessage.timestamp) {
					return `${senderPrefix}📸 Photo message`;
				}
				// Otherwise it's an empty/fresh conversation with no messages yet.
				return `${senderPrefix}No message yet`.trim();
			}
			// Truncate the preview if it's longer than 28 characters
			let text = lastMessage.preview;
			if (text.length > 28) {
				text = text.substring(0, 28) + '...';
			}
			return `${senderPrefix}${text}`.trim();
		}
		return 'No message yet';
	  },
	  formatTimestamp(timestamp) {
		if (timestamp) {
			const date = new Date(timestamp);
			return date.toLocaleString(); // Format timestamp into a readable date
		}
		return 'No timestamp';
	  },
	},
  };
  </script>
  
  <style scoped>
  .list-group-item {
	cursor: pointer;
  }
  .list-group-item.active {
	background-color: #007bff;
	color: #fff;
  }
  .text-truncate {
	overflow: hidden;
	white-space: nowrap;
	text-overflow: ellipsis;
  }
  </style>
  