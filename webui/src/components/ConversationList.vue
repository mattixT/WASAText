<script>
  import Conversation from "@/components/Conversation.vue";
  
  export default {
    components: {
      Conversation,
    },
    props: {
      conversations: {
        type: Array,
        required: true,
      },
      selectedConversation: {
        type: Object,
        default: null,
      },
    },
    methods: {
      selectConversation(conversation) {
        this.$emit("select", conversation);
      },
    },
  };
  </script>

<template>
  <div>
    <div class="d-grid gap-2">
        <button class="btn btn-primary w-100" @click="$emit('search')">
          <i class="bi bi-search me-2"></i> Start a new direct chat
        </button>
        <button class="btn btn-success w-100" @click="$emit('new')">
          <i class="bi bi-people-fill me-2"></i> Create group
        </button>
      </div>
    <div class="p-3 border-bottom bg-light">
      <div class="d-flex justify-content-between align-items-center mb-2">
        <h2 class="h5 mb-0">Chats</h2>
      </div>
    </div>
    <ul class="list-group list-group-flush">
      <Conversation
        v-for="conversation in conversations"
        :key="conversation.conversationId"
        :conversation="conversation"
        :isActive="selectedConversation && selectedConversation.conversationId === conversation.conversationId"
        @select="selectConversation(conversation)"
      />
    </ul>
  </div>
</template>
  
<style scoped>
  .border-bottom {
    border-bottom: 1px solid #ddd;
  }
</style>
  