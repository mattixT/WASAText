// ChatView.vue
<script>
import { getMyConversations, addConversation, addToGroup, setMyUserName, setGroupName, setMyPhoto, searchUsers, makeFullUrl  } from "@/services/axios";
import ConversationList from "@/components/ConversationList.vue";
import ChatWindow from "@/components/ChatWindow.vue";
import SearchDialog from "@/components/SearchDialog.vue";
import NewGroupDialog from "@/components/NewGroupDialog.vue";
import AddMemberDialog from "@/components/AddMemberDialog.vue";
import ForwardModal from "../components/ForwardModal.vue";
import ChangeUsernameDialog from "../components/ChangeUsernameDialog.vue";
import ChangeGroupNameDialog from "../components/ChangeGroupNameDialog.vue";

export default {
  components: { ConversationList, ChatWindow, SearchDialog, NewGroupDialog, AddMemberDialog, ForwardModal, ChangeUsernameDialog, ChangeGroupNameDialog },
  data() {
    return {
      conversations: [],
      selectedConversation: null,
      errormsg: null,
      loading: false,
      messageToForward: null,
      conversationIdToForward: null,
      username: localStorage.getItem("username"),
      userPhoto: localStorage.getItem("userPhoto"),
      groupChangeName: null,
      conversationsPoller: null,
    };
  },
  computed: {
    userPhotoSrc() {
      return this.userPhoto ? makeFullUrl(this.userPhoto) : null;
    }
  },
  mounted() {
    this.setUserPhoto(this.username);
    this.refresh();
    this.startConversationsPolling();
    document.addEventListener('visibilitychange', this.handleVisibilityChange);
  },
  methods: {
    startConversationsPolling() {
      this.stopConversationsPolling();
      this.conversationsPoller = setInterval(() => this.refresh(), 8000);
    },
    stopConversationsPolling() {
      if (this.conversationsPoller) {
        clearInterval(this.conversationsPoller);
        this.conversationsPoller = null;
      }
    },
    handleVisibilityChange() {
      if (document.hidden) {
        this.stopConversationsPolling();
      } else {
        this.startConversationsPolling();
      }
    },
    async refresh() {
		  this.loading = true;
      this.errormsg = null;

      try {
        const userId = localStorage.getItem("userId"); // Get the userId
        if (!userId) {
          throw new Error("User ID not found. Please log in again.");
        }

        // Make the API call
        console.log("Getting conversations");
        const response = await getMyConversations(userId);
        this.conversations = response;

        // Keep the selected conversation in sync with the latest server data so the header updates live
        if (this.selectedConversation && Array.isArray(response)) {
          const updated = response.find(c => c.conversationId === this.selectedConversation.conversationId);
          if (updated) {
            // merge to preserve any local-only fields while updating name/photo/title/etc.
            this.selectedConversation = { ...this.selectedConversation, ...updated };
          }
        }
      } catch (error) {
        console.error("Error refreshing conversations:", error);
        this.errormsg = "Failed to load conversations.";
      } finally {
        this.loading = false;
      }
    },
    selectConversation(conversation) {
      this.selectedConversation = conversation;
    },
    searchUser() {
      // Open the search dialog
      this.$refs.searchDialog.open();
    },
    async selectUserFromSearch(user) {
      console.log("User selected from search:", user);
      try {
        // Call the API to create the conversation
        const userId = localStorage.getItem("userId");
        if (!userId) {
          throw new Error("User ID not found. Please log in again.");
        }

        // Create the new conversation using the target user's id
        const resp = await addConversation(userId, user.userId, "direct");

        // The API returns { conversations: [ ...summary ] } on create — pick the first
        const created = resp?.conversations?.[0] || resp?.conversations?.[0];
        const convId = created?.id || created?.conversationId || null;

        // Map server conversation summary to frontend shape
        const mapped = {
          conversationId: convId,
          kind: created?.kind || created?.type || 'direct',
          name: created?.title || created?.name || (user.name || 'Conversation'),
          photoUrl: created?.photoUrl || created?.photo || null,
          lastMessage: { preview: created?.lastSnippet || '', timestamp: created?.lastMessageAt || null },
          unreadCount: created?.unreadCount || 0,
        };

        // Insert into local conversations list if not present
        if (convId) {
          const exists = this.conversations.find(c => c.conversationId === convId);
          if (!exists) this.conversations.unshift(mapped);

          // Select the newly created conversation so the user can type the first message
          this.selectedConversation = mapped;
        }

        // Optionally refresh in background to sync server state
        this.refresh();
      } catch (error) {
        console.error("Error starting conversation:", error);
        this.errormsg = "Failed to create conversation.";
      }
    },
    newGroup() {
      this.$refs.newGroupDialog.open();
    },
    async handleCreateGroup(groupData) {
      console.log("Creating group:", groupData);
      try {
        const userId = localStorage.getItem("userId");
        if (!userId) {
          throw new Error("User ID not found. Please log in again.");
        }

        // Add the first user to the group
        const groupMember = groupData.users[0];
        // build payload for group creation: member user ids array (strings like 'u_123')
        const memberIds = groupData.users.map(u => u.userId);
        const payload = { groupName: groupData.name, memberUserIds: memberIds };
        const groupResponse = await addConversation(userId, payload, 'group');

        // The API returns the created conversation summary under conversations[0]
        const created = groupResponse?.conversations?.[0] || null;
        const groupId = created?.id || created?.conversationId || null;

        // Ensure name is set on the server (defensive): API already accepts groupName but keep flow
        if (groupId) {
          await setGroupName(userId, groupId, groupData.name);

          // Map to frontend shape and select the new group conversation
          const mapped = {
            conversationId: groupId,
            kind: created?.kind || 'group',
            name: created?.title || groupData.name || 'Group',
            photoUrl: created?.photoUrl || null,
            lastMessage: { preview: created?.lastSnippet || '', timestamp: created?.lastMessageAt || null },
            unreadCount: created?.unreadCount || 0,
          };
          this.conversations.unshift(mapped);
          this.selectedConversation = mapped;
        }

        // Refresh in background to synchronize any extra data
        this.refresh();
      } catch (error) {
        console.error("Error creating group:", error);
        this.errormsg = "Failed to create group.";
      }
    },
    refreshAndDeselect() {
      this.refresh();
      this.selectedConversation = null;
    },
    handleAddMember(conversation) {
      this.$refs.addMemberDialog.open(conversation.conversationId);
    },
    handleForwardMessage({ message, conversationId }) {
      this.messageToForward = message;
      this.conversationIdToForward = conversationId;
      this.$refs.forwardModal.open();
    },
    handleConversationEmpty(conversationId) {
      // Keep empty groups visible; remove empty directs only
      const conv = this.conversations.find(c => c.conversationId === conversationId);
      if (conv && (conv.kind === 'group' || conv.type === 'group')) {
        return;
      }

      this.conversations = this.conversations.filter(
        (c) => c.conversationId !== conversationId
      );

      if (this.selectedConversation && this.selectedConversation.conversationId === conversationId) {
        this.selectedConversation = null;
      }
    },
    changeUsername() {
      this.$refs.changeUsernameDialog.open();
    },
    async handleUsernameChange(newUsername) {
      try {
        // Retrieve the user ID from localStorage
        const userId = localStorage.getItem("userId");
        if (!userId) {
          throw new Error("User ID not found. Please log in again.");
        }
        // Call the API to update the username
        await setMyUserName(userId, newUsername);

        // Update the username
        this.username = newUsername;
        localStorage.setItem("username", newUsername);
        console.log(`Username updated successfully ${newUsername}`);

        // Immediately refresh conversations so all visible names reflect the change
        await this.refresh();
      } catch (error) {
        console.error("Error changing username:", error);
        alert(error.response.data);
      }
    },
    changeGroupName(conversation) {
      this.groupChangeName = conversation;
      this.$refs.changeGroupNameDialog.open();
    },
    async handleGroupNameChanged(newGroupName) {
      try {
        const userId = localStorage.getItem("userId");
        const groupId = this.groupChangeName.conversationId;
        if (!userId || !groupId) {
          throw new Error("User ID or Group ID not found.");
        }

        // Call the API to set the new group name
        await setGroupName(userId, groupId, newGroupName);

        // Update the group's name in the local state or refetch the conversation
        console.log(`Group name updated to: ${newGroupName}`);
        this.selectedConversation.name = newGroupName;
        await this.refresh();
      } catch (error) {
        console.error("Error updating group name:", error);
        this.errormsg = "Failed to update group name.";
      }
    },
    openPhotoDialog() {  
      this.$refs.photoUploadInput.click();
    },
    async handlePhotoUpload(event) {
      try {
        const file = event.target.files[0];
        if (file) {
          const userId = localStorage.getItem("userId");
          if (!userId) {
            console.error("User ID not found. Please log in again.");
            return;
          }

          // Send the photo file to the server
          const response = await setMyPhoto(userId, file);
          // server returns photoUrl in response
          localStorage.setItem('userPhoto', response.photoUrl || response.photo || '');
          this.userPhoto = response.photoUrl || response.photo || '';

          console.log("Photo updated successfully!");

          // Refresh conversations so avatars update everywhere (list, headers, etc.)
          await this.refresh();
        }
      } catch (error) {
        console.error("Error uploading photo:", error);
      }
    },
    async setUserPhoto(username) {
      try {
        const userId = localStorage.getItem("userId");
        if (!userId) {
          throw new Error("User ID not found. Please log in again.");
        }

        const userDetails = await searchUsers(userId, username);
        if (Array.isArray(userDetails) && userDetails.length > 0) {
          const u = userDetails[0];
          const photoUrl = u.photoUrl || u.photo || null;
          if (photoUrl) {
            localStorage.setItem('userPhoto', photoUrl);
            this.userPhoto = photoUrl;
          }
        }
      } catch (error) {
        console.error("Error setting user photo from search:", error);
        this.errormsg = "Failed to retrieve user photo.";
      }
    },
    logout() {
      const username = localStorage.getItem("username");

      localStorage.removeItem("userId");
      localStorage.removeItem("username");
      localStorage.removeItem("userPhoto");

      console.log(`${username} logged out successfully.`);

      this.$router.push("/login");
    },
  },
  beforeUnmount() {
    this.stopConversationsPolling();
    document.removeEventListener('visibilitychange', this.handleVisibilityChange);
  },
};
</script>


<template>
	<div class="container-fluid vh-100">
    <!-- User Bar -->
    <div class="row bg-custom-gray text-dark py-2 px-4 align-items-center" style="height: 10%;">
      <div class="col d-flex align-items-center">
    <img v-if="userPhotoSrc" :src="userPhotoSrc" alt="User Photo" class="user-photo me-2" style="width: 40px; height: 40px; border-radius: 50%; object-fit: cover;" />
        <i v-else class="bi bi-person-circle me-2" style="font-size: 30px;"></i>
        <h5 class="mb-0">{{ username }}</h5>
      </div>
      <div class="col text-end">
        <button class="btn btn-light btn-sm" @click="changeUsername">Change Username</button>
        <button v-if="!userPhoto" class="btn btn-light btn-sm ms-2" @click="openPhotoDialog">Add Photo</button>
        <button v-if="userPhoto" class="btn btn-light btn-sm ms-2" @click="openPhotoDialog">Change Photo</button>
        <button class="btn btn-danger btn-sm ms-2" @click="logout">Logout</button>
      </div>
    </div>
    
	  <div class="row" style="height: 90%;">
      <!-- Conversation List -->
      <div class="col-md-4 col-lg-3 border-end px-0 bg-light" style="height: 100%;">
        <ConversationList
        :conversations="conversations"
        :selectedConversation="selectedConversation"
        @select="selectConversation"
        @refresh="refresh"
        @search="searchUser"
        @new="newGroup"
        />
      </div>
    
      <!-- Chat Window -->
      <div class="col-md-8 col-lg-9 px-0" style="height: 100%;">
        <ChatWindow
          v-if="selectedConversation"
          :key="`${selectedConversation.conversationId}-${selectedConversation.name || ''}-${selectedConversation.photoUrl || ''}`"
          :conversation="selectedConversation"
          @message-sent="refresh"
          @leave-group="refreshAndDeselect" @add-member="handleAddMember"
          @message-forward="handleForwardMessage" @change-group-name="changeGroupName"
          @change-group-photo="refresh" @conversation-empty="handleConversationEmpty"
        />
        <div v-else class="h-100 d-flex align-items-center justify-content-center">
          <p class="text-muted">Select a conversation to view messages</p>
        </div>
      </div>
	  </div>
  
	  <ErrorMsg v-if="errormsg" :msg="errormsg" />

    <!-- Search Dialog -->
    <SearchDialog
      ref="searchDialog"
      @select="selectUserFromSearch"
    />
    <!-- New Group Dialog -->
    <NewGroupDialog
      ref="newGroupDialog"
      @create-group="handleCreateGroup"
    />
    <!-- Add Member Dialog -->
    <AddMemberDialog
      ref="addMemberDialog"
    />

    <!-- Froward Modal -->
    <ForwardModal
      ref="forwardModal"
      :conversationId="conversationIdToForward"
      :message="messageToForward"
      :originConversation="selectedConversation"
      @forward-sent="refreshAndDeselect"
    />

    <!-- Change Username Dialog -->
    <ChangeUsernameDialog
      ref="changeUsernameDialog"
      @username-changed="handleUsernameChange"
    />

    <!-- Change GroupName Dialog -->
    <ChangeGroupNameDialog
		  :conversation="groupChangeName"
		  @group-name-changed="handleGroupNameChanged"
		  ref="changeGroupNameDialog"
	  />

    <!-- Upload the photo -->
    <input
      ref="photoUploadInput"
      type="file"
      accept="image/*"
      style="display: none;"
      @change="handlePhotoUpload"
    />
	</div>
</template>

<style scoped>
.border-end {
  border-right: 1px solid #ddd;
}

.bg-custom-gray {
  background-color: #ddd;
}
</style>