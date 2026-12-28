<script setup lang="ts">
import {computed} from "vue";
import {Monitor} from "lucide-vue-next";
import type {Config,Device} from "./types";
const props=defineProps<{c:Config;devices:Device[]}>();
const boards=computed(()=>props.devices.filter(d=>d.Kind===0&&d.Direct));
const effect=computed({
get:()=>props.c.BoardFixed && boards.value.some(d=>d.Split)?"fixed":props.c.TowerHold?"hold":"sync",
set:(value:string)=>{props.c.BoardFixed=value==="fixed";props.c.TowerHold=value==="hold"}
});
</script>
<template>
<section v-if="boards.length">
<h3><Monitor/>Éclairage de la tour</h3>
<label>Effet<select v-model="effect" id="tower-effect">
<option value="sync">Suivre le profil</option>
<option value="hold">Dégradé immobile</option>
<option v-if="boards.some(d=>d.Split)" value="fixed">Première couleur du profil</option>
</select></label>
<p v-for="board in boards" :key="board.ID">{{board.Name}} · {{c.Maps[board.ID].Enabled?board.Count+" LED":"Pilotage désactivé dans Disposition"}}</p>
</section>
</template>
