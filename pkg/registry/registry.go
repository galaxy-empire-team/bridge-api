package registry

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	"github.com/galaxy-empire-team/bridge-api/pkg/consts"
)

type Registry struct {
	buildings        map[consts.BuildingID]BuildingStats
	fleet            map[consts.FleetUnitID]FleetUnitStats
	researches       map[consts.ResearchID]ResearchStats
	missions         map[consts.MissionID]consts.MissionType
	notifications    map[consts.NotificationID]consts.NotificationType
	boosts           map[consts.BoostID]BoostStats
	moonBoosts       map[consts.MoonBoostID]MoonBoostStats
	npcStats         map[consts.PlanetPositionZ]NPCStats
	traderStats      map[consts.TraderItemID]TraderItemStats
	onboardingStages map[consts.OnboardingID]OnboardingStage

	zeroLvlBuildings  map[consts.BuildingType]consts.BuildingID
	zeroLvlResearches map[consts.ResearchType]consts.ResearchID
}

func New(ctx context.Context, connPool *pgxpool.Pool) (*Registry, error) {
	r := &Registry{}

	err := r.fillBuildingStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillBuildingStats(): %w", err)
	}

	err = r.fillFleetStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("getFleetStats(): %w", err)
	}

	err = r.fillResearchStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillResearchStats(): %w", err)
	}

	err = r.fillMissionMapping(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillMissionMapping(): %w", err)
	}

	err = r.fillNotificationMapping(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillNotificationMapping(): %w", err)
	}

	err = r.fillNPCStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillNPCStats(): %w", err)
	}

	err = r.fillBoostStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillBoostStats(): %w", err)
	}

	err = r.fillMoonBoostStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillMoonBoostStats(): %w", err)
	}

	err = r.fillTraderStats(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillTraderStats(): %w", err)
	}

	err = r.fillOnboardingStages(ctx, connPool)
	if err != nil {
		return nil, fmt.Errorf("fillOnboardingStages(): %w", err)
	}

	return r, nil
}

type buildingBonuses struct {
	FleetBuildSpeed float32 `json:"fleet_build_speed,omitempty"`
	ResearchSpeed   float32 `json:"research_speed,omitempty"`
	BuildSpeed      float32 `json:"building_speed,omitempty"`
}

func (r *Registry) fillBuildingStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getBuildingStatsQuery = `
		SELECT 
			id,
			building_type, 
			level, 
			metal_cost,
			crystal_cost,
			gas_cost,
			production_s,
			bonuses,
			upgrade_time_s
		FROM session_beta.s_buildings;
	`

	var bonuses buildingBonuses

	r.buildings = make(map[consts.BuildingID]BuildingStats)
	r.zeroLvlBuildings = make(map[consts.BuildingType]consts.BuildingID)

	rows, err := pool.Query(ctx, getBuildingStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var BuildingStats BuildingStats

		err = rows.Scan(
			&BuildingStats.ID,
			&BuildingStats.Type,
			&BuildingStats.Level,
			&BuildingStats.MetalCost,
			&BuildingStats.CrystalCost,
			&BuildingStats.GasCost,
			&BuildingStats.ProductionS,
			&bonuses,
			&BuildingStats.UpgradeTimeS,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		if BuildingStats.Level == 0 {
			r.zeroLvlBuildings[BuildingStats.Type] = BuildingStats.ID
		}

		BuildingStats.Bonuses = BuildingBonuses(bonuses)

		r.buildings[BuildingStats.ID] = BuildingStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

func (r *Registry) fillFleetStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getFleetStatsQuery = `
		SELECT 
			id,
			ship_type,
			attack,
			defense,
			speed,
			cargo_capacity,
			metal_cost,
			crystal_cost,
			gas_cost,
			gas_start_cost,
			build_time_s
		FROM session_beta.s_fleet;
	`

	r.fleet = make(map[consts.FleetUnitID]FleetUnitStats)

	rows, err := pool.Query(ctx, getFleetStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var fleetUnitStats FleetUnitStats

		err = rows.Scan(
			&fleetUnitStats.ID,
			&fleetUnitStats.Type,
			&fleetUnitStats.Attack,
			&fleetUnitStats.Defense,
			&fleetUnitStats.Speed,
			&fleetUnitStats.CargoCapacity,
			&fleetUnitStats.MetalCost,
			&fleetUnitStats.CrystalCost,
			&fleetUnitStats.GasCost,
			&fleetUnitStats.GasStartCost,
			&fleetUnitStats.BuildTimeSec,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		r.fleet[fleetUnitStats.ID] = fleetUnitStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

type researchBonuses struct {
	AvaliableColonizePlanetCount uint8   `json:"availiable_colonize_count"`
	ProductionSpeedMuliplier     float32 `json:"resource_gain_multiplier"`
	FleetCostReduce              float32 `json:"fleet_cost_reduce_percent"`
	FleetConstructTimeReduce     float32 `json:"fleet_construct_time_reduce_percent"`

	AttackPower        float32 `json:"attack_power_multiplier"`
	ArmorPower         float32 `json:"armor_strength_multiplier"`
	LootNPCMuliplier   float32 `json:"npc_loot_multiplier"`
	SpyChanceMuliplier float32 `json:"success_spy_chance_multiplier"`
}

func (r *Registry) fillResearchStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getResearchStatsQuery = `
		SELECT 
			id,
			research_type,
			level,
			metal_cost,
			crystal_cost,
			gas_cost,
			bonuses,
			research_time_s
		FROM session_beta.s_researches;
	`

	var bonuses researchBonuses

	r.researches = make(map[consts.ResearchID]ResearchStats)
	r.zeroLvlResearches = make(map[consts.ResearchType]consts.ResearchID)

	rows, err := pool.Query(ctx, getResearchStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var researchStats ResearchStats

		err = rows.Scan(
			&researchStats.ID,
			&researchStats.Type,
			&researchStats.Level,
			&researchStats.MetalCost,
			&researchStats.CrystalCost,
			&researchStats.GasCost,
			&bonuses,
			&researchStats.ResearchTimeS,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		if researchStats.Level == 0 {
			r.zeroLvlResearches[researchStats.Type] = researchStats.ID
		}

		researchStats.Bonuses = ResearchBonuses{
			AvaliableColonizePlanetCount: bonuses.AvaliableColonizePlanetCount,
			ProductionSpeedMuliplier:     bonuses.ProductionSpeedMuliplier,
			FleetCostReduce:              bonuses.FleetCostReduce,
			FleetConstructTimeReduce:     bonuses.FleetConstructTimeReduce,
			AttackPower:                  bonuses.AttackPower,
			ArmorPower:                   bonuses.ArmorPower,
			LootingNPCMuliplier:          bonuses.LootNPCMuliplier,
			SpyChanceMuliplier:           bonuses.SpyChanceMuliplier,
		}

		r.researches[researchStats.ID] = researchStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

func (r *Registry) fillNotificationMapping(ctx context.Context, pool *pgxpool.Pool) error {
	const getNotificationMappingQuery = `
		SELECT 
			id,
			notification_type
		FROM session_beta.s_notifications;
	`

	r.notifications = make(map[consts.NotificationID]consts.NotificationType)

	rows, err := pool.Query(ctx, getNotificationMappingQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var (
			id               consts.NotificationID
			notificationType consts.NotificationType
		)

		err = rows.Scan(
			&id,
			&notificationType,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		r.notifications[id] = notificationType
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

func (r *Registry) fillMissionMapping(ctx context.Context, pool *pgxpool.Pool) error {
	const getMissionMappingQuery = `
		SELECT
			id,
			mission_type
		FROM session_beta.s_missions;
	`

	r.missions = make(map[consts.MissionID]consts.MissionType)

	rows, err := pool.Query(ctx, getMissionMappingQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var (
			id          consts.MissionID
			missionType consts.MissionType
		)

		err = rows.Scan(
			&id,
			&missionType,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		r.missions[id] = missionType
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

type fleetCount struct {
	ID    consts.FleetUnitID `json:"id"`
	Count uint64             `json:"count"`
}

type resources struct {
	Metal   uint64 `json:"metal"`
	Crystal uint64 `json:"crystal"`
	Gas     uint64 `json:"gas"`
}

func (r *Registry) fillNPCStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getMissionMappingQuery = `
		SELECT
			tier,
			name,
			coordinate,
			fleet,
			loot_fleet,
			researches,
			resources
		FROM session_beta.s_npc;
	`

	r.npcStats = make(map[consts.PlanetPositionZ]NPCStats)

	rows, err := pool.Query(ctx, getMissionMappingQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	var (
		fleet     []fleetCount
		lootFleet []fleetCount
		resources resources
	)

	for rows.Next() {
		var stat NPCStats

		err = rows.Scan(
			&stat.Tier,
			&stat.Name,
			&stat.PositionZ,
			&fleet,
			&lootFleet,
			&stat.Researches,
			&resources,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		stat.Fleet = lo.Map(fleet, func(f fleetCount, _ int) FleetUnitCount {
			return FleetUnitCount(f)
		})

		stat.LootFleet = lo.Map(lootFleet, func(f fleetCount, _ int) FleetUnitCount {
			return FleetUnitCount(f)
		})

		stat.Resources = Resources{
			Metal:   resources.Metal,
			Crystal: resources.Crystal,
			Gas:     resources.Gas,
		}

		r.npcStats[stat.PositionZ] = stat
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

func (r *Registry) fillBoostStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getBoostStatsQuery = `
		SELECT 
			id,
			tier,
			duration_s
		FROM session_beta.s_boosts;
	`

	r.boosts = make(map[consts.BoostID]BoostStats)

	rows, err := pool.Query(ctx, getBoostStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var boostStats BoostStats

		err = rows.Scan(
			&boostStats.ID,
			&boostStats.Tier,
			&boostStats.DurationS,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		r.boosts[boostStats.ID] = boostStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

func (r *Registry) fillMoonBoostStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getMoonBoostStatsQuery = `
		SELECT 
			id,
			matter_cost,
			duration_s
		FROM session_beta.s_moon_boosts;
	`

	r.moonBoosts = make(map[consts.MoonBoostID]MoonBoostStats)

	rows, err := pool.Query(ctx, getMoonBoostStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var moonBoostStats MoonBoostStats

		err = rows.Scan(
			&moonBoostStats.ID,
			&moonBoostStats.MatterCost,
			&moonBoostStats.DurationS,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		r.moonBoosts[moonBoostStats.ID] = moonBoostStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

type traderItemBoost struct {
	ID    consts.BoostID `json:"id"`
	Count uint64         `json:"count"`
}

type traderItemSpaceship struct {
	ID    consts.FleetUnitID `json:"id"`
	Count uint64             `json:"count"`
}

type traderItemAutoMistLaunch struct {
	Count uint64 `json:"count"`
}

func (r *Registry) fillTraderStats(ctx context.Context, pool *pgxpool.Pool) error {
	const getTraderStatsQuery = `
		SELECT 
			id,
			metal_cost,
			crystal_cost,
			gas_cost,
			matter_cost,
			doreye_cost,
			item_type,
			item
		FROM session_beta.s_trader;
	`

	r.traderStats = make(map[consts.TraderItemID]TraderItemStats)

	rows, err := pool.Query(ctx, getTraderStatsQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var (
			traderStats TraderItemStats
			item        []byte
		)

		err = rows.Scan(
			&traderStats.ID,
			&traderStats.Cost.Metal,
			&traderStats.Cost.Crystal,
			&traderStats.Cost.Gas,
			&traderStats.Cost.Matter,
			&traderStats.Cost.Doreye,
			&traderStats.ItemType,
			&item,
		)

		switch traderStats.ItemType {
		case consts.TraderItemTypeBoost:
			var boost traderItemBoost

			err = json.Unmarshal(item, &boost)
			if err != nil {
				return fmt.Errorf("json.Unmarshal(): %w", err)
			}

			traderStats.Item = TraderItemBoost(boost)
		case consts.TraderItemTypeSpaceship:
			var spaceship traderItemSpaceship

			err = json.Unmarshal(item, &spaceship)
			if err != nil {
				return fmt.Errorf("json.Unmarshal(): %w", err)
			}

			traderStats.Item = TraderItemSpaceship(spaceship)
		case consts.TraderItemTypeAutoMistLaunch:
			var autoMistLaunch traderItemAutoMistLaunch

			err = json.Unmarshal(item, &autoMistLaunch)
			if err != nil {
				return fmt.Errorf("json.Unmarshal(): %w", err)
			}

			traderStats.Item = TraderItemAutoMistLaunch(autoMistLaunch)
		case consts.TraderItemTypeMoon:
			traderStats.Item = TraderItemMoon{}
		default:
			return fmt.Errorf("unknown trader item type: %s", traderStats.ItemType)
		}

		r.traderStats[traderStats.ID] = traderStats
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}

type onboardingTask struct {
	Type   consts.OnboardingTaskType   `json:"type"`
	ID     uint64                      `json:"id"`
	Count  uint64                      `json:"count"`
	Action consts.OnboardingTypeAction `json:"action"`
}

type onboardingResources struct {
	Metal   uint64 `json:"metal"`
	Crystal uint64 `json:"crystal"`
	Gas     uint64 `json:"gas"`
	Matter  uint64 `json:"matter"`
	Doreye  uint64 `json:"doreye"`
}

type onboardingReward struct {
	Resources onboardingResources `json:"resources"`
	Fleet     []fleetCount        `json:"fleet"`
}

func (r *Registry) fillOnboardingStages(ctx context.Context, pool *pgxpool.Pool) error {
	const getOnboardingStagesQuery = `
		SELECT
			id,
			tasks,
			rewards
		FROM session_beta.s_onboardings;
	`

	r.onboardingStages = make(map[consts.OnboardingID]OnboardingStage)

	rows, err := pool.Query(ctx, getOnboardingStagesQuery)
	if err != nil {
		return fmt.Errorf("pool.Query(): %w", err)
	}

	for rows.Next() {
		var (
			onboardingStage OnboardingStage
			tasks           []onboardingTask
			rewards         onboardingReward
		)

		err = rows.Scan(
			&onboardingStage.ID,
			&tasks,
			&rewards,
		)
		if err != nil {
			return fmt.Errorf("rows.Scan(): %w", err)
		}

		onboardingStage.Tasks = lo.Map(tasks, func(task onboardingTask, _ int) OnboardingTask {
			return OnboardingTask(task)
		})

		onboardingStage.Rewards = OnboardingReward{
			Resources: Resources{
				Metal:   rewards.Resources.Metal,
				Crystal: rewards.Resources.Crystal,
				Gas:     rewards.Resources.Gas,
				Matter:  rewards.Resources.Matter,
				Doreye:  rewards.Resources.Doreye,
			},
			Fleet: lo.Map(rewards.Fleet, func(f fleetCount, _ int) FleetUnitCount {
				return FleetUnitCount(f)
			}),
		}

		r.onboardingStages[onboardingStage.ID] = onboardingStage
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("rows.Err(): %w", err)
	}

	return nil
}
