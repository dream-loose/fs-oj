<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import MdToolbar from '@/components/common/MdToolbar.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import { fromNow } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import type { Discussion } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { assetUrl } from '@/api/social'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const post = ref<Discussion | null>(null)
const loading = ref(true)
const loadError = ref('')
// 被驳回的题解：后端直接 410，页面不再渲染正文，只留一句说明和（作者本人的）删除入口
const rejected = ref<{ authorId: number; title: string } | null>(null)
const commentText = ref('')
// 同一篇详情可能因为路由切换被并发加载多次，用序号丢掉过期回包
let loadSeq = 0
const commentEl = ref<HTMLTextAreaElement | null>(null)
const submitting = ref(false)
const replyTo = ref<{ id: number; name: string } | null>(null)

const comments = computed(() => post.value?.comments || [])

// 作者能删自己的，管理员能删任何一篇
const canDelete = computed(() => {
  if (!post.value || !auth.user) return false
  return auth.user.id === post.value.authorId || auth.user.role === 'admin'
})

async function removePost() {
  if (!post.value) return
  const isSolution = post.value.type === 'solution'
  const tip = `删除${isSolution ? '这篇题解' : '这个帖子'}？\n评论和点赞会一起删掉，删了找不回来。${
    isSolution && post.value.status === 'approved' ? '\n它已经通过审核并加过社区贡献 8 分，删除会把这 8 分退回。' : ''
  }`
  if (!window.confirm(tip)) return
  try {
    await discussionApi.remove(post.value.id)
    ui.toast('已删除', 'success')
    if (post.value.problemDisplayId) router.replace(`/problems/${post.value.problemDisplayId}`)
    else if (isSolution) router.replace('/discuss?type=solution')
    else router.replace('/discuss')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

// 被驳回的题解：正文已经不再展示，这里只补一个“作者能自己删掉”的入口
const rejectedId = computed(() => Number(route.params.id))
const canDeleteRejected = computed(
  () => !!rejected.value && !!auth.user && (auth.user.id === rejected.value.authorId || auth.user.role === 'admin')
)

async function removeRejected() {
  if (!window.confirm('删除这篇被驳回的题解？删了找不回来。')) return
  try {
    await discussionApi.remove(rejectedId.value)
    ui.toast('题解已删除', 'success')
    router.replace('/discuss?type=solution')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

async function load(id: string) {
  const seq = ++loadSeq
  loading.value = true
  loadError.value = ''
  rejected.value = null
  try {
    post.value = await discussionApi.detail(id)
    if (seq !== loadSeq) return
    discussionApi.view(id).catch(() => {})
  } catch (e: any) {
    if (seq !== loadSeq) return
    // 冷启动时可能出现“请求先发出去、登录态还没就绪”的时序问题：
    // 自己写的题解被驳回后本该能看见，若回包说作者是我却给了 410，退一次重试。
    if (e?.code === 410 && auth.user && Number(e?.data?.authorId) === auth.user.id) {
      await new Promise((r) => setTimeout(r, 400))
      try {
        const again = await discussionApi.detail(id)
        if (seq === loadSeq) {
          post.value = again
          return
        }
      } catch {
        /* 落回下面的 410 处理 */
      }
    }
    post.value = null
    if (e?.code === 410) {
      rejected.value = { authorId: Number(e?.data?.authorId || 0), title: '' }
    } else {
      loadError.value = e?.message || '内容不存在'
    }
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

async function toggleLike() {
  if (!auth.isLoggedIn) return router.push({ path: '/login', query: { redirect: route.fullPath } })
  if (!post.value) return
  const res = await discussionApi.toggleLike(post.value.id)
  post.value.liked = res.liked
  post.value.likeCount = res.likeCount
}

async function toggleCommentLike(id: number, index: number) {
  if (!auth.isLoggedIn) return router.push({ path: '/login', query: { redirect: route.fullPath } })
  const res = await discussionApi.likeComment(id)
  if (post.value?.comments) {
    post.value.comments[index].liked = res.liked
    post.value.comments[index].likeCount = res.likeCount
  }
}

function setReply(id: number, name: string) {
  replyTo.value = { id, name }
  commentText.value = `@${name} `
}

async function submitComment() {
  if (!auth.isLoggedIn) return router.push({ path: '/login', query: { redirect: route.fullPath } })
  if (!post.value || !commentText.value.trim()) return
  submitting.value = true
  try {
    await discussionApi.comment(post.value.id, commentText.value.trim(), replyTo.value?.id)
    commentText.value = ''
    replyTo.value = null
    post.value = await discussionApi.detail(String(post.value.id))
    ui.toast('评论已发布', 'success')
  } finally {
    submitting.value = false
  }
}

onMounted(() => load(String(route.params.id)))
watch(
  () => route.params.id,
  (id) => id && load(String(id))
)

</script>

<template>
  <div class="page-wrap">
    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <!-- 题解被驳回 -->
    <div v-else-if="rejected" class="card">
      <div class="p-5">
        <span class="badge badge-red">已驳回</span>
        <h1 class="mt-3 page-title">这篇题解已被驳回，不再展示</h1>
        <p class="mt-2 text-[13px] leading-6 text-ink-500">
          驳回理由已经通过站内信发给作者。想重写的话，去题目页点「写题解」重新提交一篇，通过审核后才会对外展示。
        </p>
        <div class="mt-4 flex items-center gap-2">
          <router-link to="/discuss?type=solution" class="btn btn-ghost btn-sm">去题解区</router-link>
          <button v-if="canDeleteRejected" class="btn btn-danger btn-sm" @click="removeRejected">删除这篇题解</button>
        </div>
      </div>
    </div>

    <div v-else-if="loadError" class="card">
      <EmptyState icon="alert" :title="loadError">
        <router-link to="/discuss" class="btn btn-primary btn-sm">去讨论区</router-link>
      </EmptyState>
    </div>

    <template v-else-if="post">
      <PageHeader :title="post.title" :tag="post.problemDisplayId || ''">
        <template #title-extra>
          <span class="badge" :class="post.type === 'solution' ? 'badge-blue' : 'badge-gray'">
            {{ post.type === 'solution' ? '题解' : '讨论' }}
          </span>
        </template>
        <template #actions>
          <button class="btn btn-sm" :class="post.liked ? 'btn-primary' : 'btn-ghost'" @click="toggleLike">
            <AppIcon name="like" size="w-3.5 h-3.5" />
            {{ post.liked ? '已赞' : '点赞' }}
            <span class="num">{{ post.likeCount }}</span>
          </button>
          <button v-if="canDelete" class="btn btn-danger btn-sm" @click="removePost">
            <AppIcon name="trash" size="w-3.5 h-3.5" />
            删除{{ post.type === 'solution' ? '题解' : '帖子' }}
          </button>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 左：正文 + 评论 -->
        <div class="min-w-0 space-y-3">
          <article class="card overflow-hidden">
            <div
              v-if="post.status && post.status !== 'approved'"
              class="mx-4 mt-4 rounded-xl px-3 py-2 text-[12px] border"
              :class="post.status === 'pending' ? 'bg-accent-50 border-accent-200 text-accent-700' : 'bg-err-50 border-err-100 text-err-700'"
            >
              <template v-if="post.status === 'pending'">这篇题解正在等管理员审核，目前只有你自己能看到。</template>
              <template v-else>
                <b>这篇题解没有通过审核，只有你自己能看到。</b>
                <div class="mt-1">{{ post.reviewNote || '可以补充思路和代码后再提交一次。' }}</div>
              </template>
            </div>

            <div class="px-5 py-4">
              <MarkdownView :content="post.content" />
            </div>
          </article>

          <!-- 评论 -->
          <section class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">评论</span>
              <span class="num text-[12px] text-ink-400">{{ comments.length }}</span>
            </div>

            <div v-if="comments.length" class="px-5 divide-y divide-ink-100">
              <div v-for="(c, i) in comments" :key="c.id" class="flex gap-2.5 py-3">
                <span class="w-8 h-8 rounded-full bg-ink-100 text-ink-500 grid place-items-center text-[12px] font-semibold shrink-0 overflow-hidden">
                  <img v-if="c.authorAvatar" :src="assetUrl(c.authorAvatar)" alt="" class="w-full h-full object-cover" />
                  <template v-else>{{ c.authorName.slice(0, 1) }}</template>
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2 text-[12px] text-ink-400">
                    <span class="text-ink-800 font-medium">{{ c.authorName }}</span>
                    <span class="num">{{ fromNow(c.createdAt) }}</span>
                  </div>
                  <MarkdownView :content="c.content" class="text-[13px] leading-6 !my-0" />
                  <div class="mt-1 flex items-center gap-3 text-[12px] text-ink-400">
                    <button class="inline-flex items-center gap-1 hover:text-brand-700 transition-colors duration-150" @click="toggleCommentLike(c.id, i)">
                      <AppIcon name="like" size="w-3.5 h-3.5" />
                      <span class="num">{{ c.likeCount }}</span>
                    </button>
                    <button class="hover:text-brand-700 transition-colors duration-150" @click="setReply(c.id, c.authorName)">回复</button>
                  </div>
                </div>
              </div>
            </div>
            <EmptyState v-else icon="chat" title="还没有评论，来说点什么" compact />

            <div v-if="!post.status || post.status === 'approved'" class="px-5 py-4 border-t border-ink-100">
              <div
                v-if="replyTo"
                class="mb-2 inline-flex items-center gap-2 text-[12px] text-ink-500 bg-ink-50 px-2.5 py-1 rounded-full"
              >
                正在回复 {{ replyTo.name }}
                <button class="text-brand-700 hover:underline" @click="replyTo = null">取消</button>
              </div>
              <textarea
                ref="commentEl"
                v-model="commentText"
                class="textarea h-28"
                :placeholder="auth.isLoggedIn ? '写下你的评论，支持 Markdown' : '登录后即可评论'"
              ></textarea>
              <div class="mt-2 flex items-center justify-between gap-2">
                <MdToolbar v-model="commentText" :textarea="commentEl" :image="false" />
                <button class="btn btn-primary btn-sm" :disabled="submitting" @click="submitComment">
                  {{ submitting ? '发布中…' : '发布评论' }}
                </button>
              </div>
            </div>
          </section>
        </div>

        <!-- 右：信息栏 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="作者">
            <div class="flex items-center gap-2.5">
              <span class="w-10 h-10 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[14px] font-semibold overflow-hidden shrink-0">
                <img v-if="post.authorAvatar" :src="assetUrl(post.authorAvatar)" alt="" class="w-full h-full object-cover" />
                <template v-else>{{ post.authorName.slice(0, 1) }}</template>
              </span>
              <div class="min-w-0">
                <span
                  class="inline-flex items-center text-[14px] font-semibold"
                  :class="(post as any).authorCheat ? 'text-amber-800' : 'text-ink-900'"
                >
                  {{ post.authorName }}<UserTag :role="(post as any).authorRole" :cheat="(post as any).authorCheat" />
                </span>
                <span class="block num text-[12px] text-ink-400">{{ fromNow(post.createdAt) }}</span>
              </div>
            </div>
          </SectionCard>

          <div class="grid grid-cols-3 gap-2">
            <StatTile label="浏览" :value="post.viewCount" icon="eye" />
            <StatTile label="评论" :value="post.commentCount" icon="chat" />
            <StatTile label="点赞" :value="post.likeCount" icon="like" tone="brand" />
          </div>

          <SectionCard title="关联题目">
            <router-link
              v-if="post.problemDisplayId"
              :to="'/problems/' + post.problemDisplayId"
              class="chip chip-outline num hover:!text-brand-700"
            >{{ post.problemDisplayId }}</router-link>
            <p v-else class="text-[12px] text-ink-400">没有关联题目</p>
          </SectionCard>
        </aside>
      </div>
    </template>
  </div>
</template>
